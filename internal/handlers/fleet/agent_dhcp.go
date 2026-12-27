package fleet

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/glueops/apiary/internal/apimiddleware"
	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
	"github.com/glueops/apiary/internal/service"
)

// DHCPDesiredView is the small half of DHCP convergence, carried on every
// heartbeat.
type DHCPDesiredView struct {
	Role   string `json:"role" enum:"none,primary,standby" doc:"none is an instruction: this host serves no network, and a Kea that apiary configured here should stop. It is only ever sent after a lookup that succeeded."`
	Digest string `json:"digest,omitempty" doc:"Of the desired DHCP state. Set for a primary, and for a standby once its pair is ready; a standby without one keeps Kea stopped."`

	HACertSHA256 string `json:"ha_cert_sha256,omitempty" doc:"Fingerprint of the HA certificate the control plane holds for this server. When it is not the agent's own, the agent uploads its certificate."`
	// Pointer: absent and false mean different things to a standby.
	PartnerRunning *bool `json:"partner_running,omitempty" doc:"For a standby in a ready pair: whether its primary is running Kea, as the control plane last heard. A standby that cannot reach a running primary stops Kea."`
}

type AgentDHCPRequest struct{}

type AgentDHCPResponse struct {
	Body struct {
		Role    string              `json:"role" enum:"none,primary,standby"`
		Digest  string              `json:"digest,omitempty"`
		Desired *tenant.DHCPDesired `json:"desired,omitempty" doc:"What to serve. Present for a primary, and for a standby once its pair is ready."`
	}
}

// DHCPLeaseLine is one lease as Kea holds it.
type DHCPLeaseLine struct {
	IP        string     `json:"ip" maxLength:"15"`
	MAC       string     `json:"mac" maxLength:"17"`
	ClientID  string     `json:"client_id,omitempty" maxLength:"765" doc:"Option 61, as hex. Colon-separated octets are accepted."`
	Hostname  string     `json:"hostname,omitempty" maxLength:"253" doc:"What the client called itself. Untrusted: sanitised again on arrival."`
	State     string     `json:"state" enum:"assigned,declined"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type AgentDHCPLeasesRequest struct {
	Body struct {
		Leases []DHCPLeaseLine `json:"leases" required:"true" maxItems:"16384" doc:"Every current lease. Replaces what was reported before."`
	}
}

type AgentDHCPLeasesResponse struct {
	Body struct {
		Kept    int `json:"kept"`
		Dropped int `json:"dropped" doc:"Leases outside the blocks this network serves, malformed, or repeated."`
	}
}

// dhcpHeartbeatView is what the heartbeat says about DHCP: nil means hold.
func dhcpHeartbeatView(ctx context.Context, svc *service.FleetService, sess *service.BeeSession) *DHCPDesiredView {
	a, err := svc.DesiredDHCPFor(ctx, sess)
	if err != nil {
		// HOLD. A lookup that failed must never read as "serve nothing", which
		// would stop every DHCP server in the estate on a database blip.
		slog.WarnContext(ctx, "could not resolve a bee's DHCP role; telling it to hold",
			"bee_id", sess.Bee.ID, "error", err)
		return nil
	}
	return &DHCPDesiredView{
		Role: a.Role, Digest: a.Digest, HACertSHA256: a.HACertSHA256, PartnerRunning: a.PartnerRunning,
	}
}

type AgentDHCPHACertRequest struct {
	Body struct {
		Cert string `json:"cert" required:"true" maxLength:"4096" doc:"This host's HA certificate, PEM. The certificate alone: a request carrying anything else, a key above all, is refused."`
	}
}

type AgentDHCPHACertResponse struct {
	Body struct {
		SHA256 string `json:"sha256" doc:"Fingerprint of the certificate as stored."`
	}
}

func registerAgentDHCP(hapi huma.API, svc *service.FleetService) {
	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-bee-dhcp",
		Method:      http.MethodGet,
		Path:        "/agent/dhcp",
		Summary:     "Fetch what this host should serve with DHCP",
		Description: "The network is the one this host's own DHCP server row names; there is no way to ask about another. " +
			"Structured rather than a rendered Kea config, so the agent keeps host details local.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityAgent,
	}, func(ctx context.Context, _ *AgentDHCPRequest) (*AgentDHCPResponse, error) {
		sess, ok := apimiddleware.BeeFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("not an authenticated bee")
		}
		a, err := svc.DesiredDHCPFor(ctx, sess)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		out := &AgentDHCPResponse{}
		out.Body.Role, out.Body.Digest, out.Body.Desired = a.Role, a.Digest, a.Desired
		return out, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-bee-dhcp-leases",
		Method:      http.MethodPost,
		Path:        "/agent/dhcp/leases",
		Summary:     "Report the leases this host's Kea holds",
		Description: "Accepted only from one of the network's DHCP servers, and only for addresses inside the blocks it serves. " +
			"The agent reports only while its own Kea is serving. The report replaces the network's leases.",
		Tags:         []string{"Fleet"},
		Security:     apimiddleware.SecurityAgent,
		MaxBodyBytes: 8 << 20,
	}, func(ctx context.Context, in *AgentDHCPLeasesRequest) (*AgentDHCPLeasesResponse, error) {
		sess, ok := apimiddleware.BeeFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("not an authenticated bee")
		}
		leases := make([]repo.DHCPLeaseReport, 0, len(in.Body.Leases))
		for _, l := range in.Body.Leases {
			leases = append(leases, repo.DHCPLeaseReport{
				IP: l.IP, MAC: l.MAC, ClientID: l.ClientID, Hostname: l.Hostname,
				State: l.State, ExpiresAt: l.ExpiresAt,
			})
		}
		kept, dropped, err := svc.ReplaceDHCPLeases(ctx, sess, leases)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		out := &AgentDHCPLeasesResponse{}
		out.Body.Kept, out.Body.Dropped = kept, dropped
		return out, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-bee-dhcp-ha-cert",
		Method:      http.MethodPut,
		Path:        "/agent/dhcp/ha-cert",
		Summary:     "Report this host's Kea HA certificate",
		Description: "Stored on this host's own DHCP server row and handed to its partner to pin. " +
			"A self-signed ECDSA P-256 certificate, valid now, alone in its PEM. The key never leaves the host.",
		Tags:         []string{"Fleet"},
		Security:     apimiddleware.SecurityAgent,
		MaxBodyBytes: 16 << 10,
	}, func(ctx context.Context, in *AgentDHCPHACertRequest) (*AgentDHCPHACertResponse, error) {
		sess, ok := apimiddleware.BeeFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("not an authenticated bee")
		}
		sha, err := svc.SetDHCPHACert(ctx, sess, in.Body.Cert)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		out := &AgentDHCPHACertResponse{}
		out.Body.SHA256 = sha
		return out, nil
	})
}
