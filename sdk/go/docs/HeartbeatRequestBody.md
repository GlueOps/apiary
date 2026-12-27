# HeartbeatRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | A URL to the JSON Schema for this object. | [optional] [readonly] 
**AgentDigest** | Pointer to **string** |  | [optional] 
**AgentVersion** | Pointer to **string** |  | [optional] 
**AppliedDhcpDigest** | Pointer to **string** | Digest of the DHCP state this host&#39;s Kea is serving. Omit if none. | [optional] 
**AppliedFirewallDigest** | Pointer to **string** | Digest of the body actually loaded, so a host that applied the right revision from a stale body is still detected as diverged. | [optional] 
**AppliedFirewallRevision** | Pointer to **int64** | The firewall revision this host has actually loaded. Omit or zero if it has applied none. | [optional] 
**AppliedMembershipDigest** | Pointer to **string** |  | [optional] 
**AppliedMembershipRevision** | Pointer to **int64** | The cluster composition this host has converged on. Omit or zero if it has converged on none. | [optional] 
**Back** | Pointer to **bool** | Withdraws a standing declaration: the host has returned. | [optional] 
**DhcpDetail** | Pointer to **string** | What went wrong, for an operator. | [optional] 
**DhcpHaPartnerUnreachable** | Pointer to **bool** | This host&#39;s Kea cannot reach its partner&#39;s HA listener. | [optional] 
**DhcpHaState** | Pointer to **string** | Kea&#39;s HA state on this host. Omit when Kea is not running in a pair. An unknown state is recorded as none. | [optional] 
**DhcpStatus** | Pointer to **string** |  | [optional] 
**ObservedAddresses** | Pointer to **[]string** | Global IPv4 and IPv6 addresses on this host&#39;s own interfaces (no loopback, link-local, or tunnel/guest interfaces). | [optional] 
**ObservedCluster** | Pointer to **string** | The corosync cluster this host is in. EMPTY STRING means standalone, which is an observation; omitting the field means this agent did not look. | [optional] 
**ObservedClusterConfig** | Pointer to **bool** |  | [optional] 
**ObservedClusterSecrets** | Pointer to **int64** |  | [optional] 
**ObservedFingerprint** | Pointer to **string** |  | [optional] 
**ObservedGuests** | Pointer to **int64** | VMs and containers registered to this host, stopped ones included. Counted from /etc/pve rather than the Proxmox API, so it survives a broken pveproxy. | [optional] 
**ObservedHostKeys** | Pointer to **[]string** | Public host keys in authorized_keys form, e.g. &#39;ssh-ed25519 AAAA...&#39;. Public material only. | [optional] 
**ObservedMembers** | Pointer to **[]string** | Node names corosync reports, this host included. | [optional] 
**ObservedNode** | Pointer to **string** |  | [optional] 
**ObservedQuorate** | Pointer to **bool** |  | [optional] 
**ObservedRootKey** | Pointer to **string** | Public material only. | [optional] 
**UnavailableForSeconds** | Pointer to **int64** | Declared BEFORE acting: how long this host expects to be unreachable, e.g. across a reboot. Until it elapses, silence from this bee is expected rather than a fault. | [optional] 
**UnavailableReason** | Pointer to **string** |  | [optional] 
**WaitSeconds** | Pointer to **int64** | Hold the request open for up to this long waiting for a task. The response is the same shape either way. | [optional] 

## Methods

### NewHeartbeatRequestBody

`func NewHeartbeatRequestBody() *HeartbeatRequestBody`

NewHeartbeatRequestBody instantiates a new HeartbeatRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHeartbeatRequestBodyWithDefaults

`func NewHeartbeatRequestBodyWithDefaults() *HeartbeatRequestBody`

NewHeartbeatRequestBodyWithDefaults instantiates a new HeartbeatRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *HeartbeatRequestBody) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *HeartbeatRequestBody) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *HeartbeatRequestBody) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *HeartbeatRequestBody) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetAgentDigest

`func (o *HeartbeatRequestBody) GetAgentDigest() string`

GetAgentDigest returns the AgentDigest field if non-nil, zero value otherwise.

### GetAgentDigestOk

`func (o *HeartbeatRequestBody) GetAgentDigestOk() (*string, bool)`

GetAgentDigestOk returns a tuple with the AgentDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentDigest

`func (o *HeartbeatRequestBody) SetAgentDigest(v string)`

SetAgentDigest sets AgentDigest field to given value.

### HasAgentDigest

`func (o *HeartbeatRequestBody) HasAgentDigest() bool`

HasAgentDigest returns a boolean if a field has been set.

### GetAgentVersion

`func (o *HeartbeatRequestBody) GetAgentVersion() string`

GetAgentVersion returns the AgentVersion field if non-nil, zero value otherwise.

### GetAgentVersionOk

`func (o *HeartbeatRequestBody) GetAgentVersionOk() (*string, bool)`

GetAgentVersionOk returns a tuple with the AgentVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentVersion

`func (o *HeartbeatRequestBody) SetAgentVersion(v string)`

SetAgentVersion sets AgentVersion field to given value.

### HasAgentVersion

`func (o *HeartbeatRequestBody) HasAgentVersion() bool`

HasAgentVersion returns a boolean if a field has been set.

### GetAppliedDhcpDigest

`func (o *HeartbeatRequestBody) GetAppliedDhcpDigest() string`

GetAppliedDhcpDigest returns the AppliedDhcpDigest field if non-nil, zero value otherwise.

### GetAppliedDhcpDigestOk

`func (o *HeartbeatRequestBody) GetAppliedDhcpDigestOk() (*string, bool)`

GetAppliedDhcpDigestOk returns a tuple with the AppliedDhcpDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppliedDhcpDigest

`func (o *HeartbeatRequestBody) SetAppliedDhcpDigest(v string)`

SetAppliedDhcpDigest sets AppliedDhcpDigest field to given value.

### HasAppliedDhcpDigest

`func (o *HeartbeatRequestBody) HasAppliedDhcpDigest() bool`

HasAppliedDhcpDigest returns a boolean if a field has been set.

### GetAppliedFirewallDigest

`func (o *HeartbeatRequestBody) GetAppliedFirewallDigest() string`

GetAppliedFirewallDigest returns the AppliedFirewallDigest field if non-nil, zero value otherwise.

### GetAppliedFirewallDigestOk

`func (o *HeartbeatRequestBody) GetAppliedFirewallDigestOk() (*string, bool)`

GetAppliedFirewallDigestOk returns a tuple with the AppliedFirewallDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppliedFirewallDigest

`func (o *HeartbeatRequestBody) SetAppliedFirewallDigest(v string)`

SetAppliedFirewallDigest sets AppliedFirewallDigest field to given value.

### HasAppliedFirewallDigest

`func (o *HeartbeatRequestBody) HasAppliedFirewallDigest() bool`

HasAppliedFirewallDigest returns a boolean if a field has been set.

### GetAppliedFirewallRevision

`func (o *HeartbeatRequestBody) GetAppliedFirewallRevision() int64`

GetAppliedFirewallRevision returns the AppliedFirewallRevision field if non-nil, zero value otherwise.

### GetAppliedFirewallRevisionOk

`func (o *HeartbeatRequestBody) GetAppliedFirewallRevisionOk() (*int64, bool)`

GetAppliedFirewallRevisionOk returns a tuple with the AppliedFirewallRevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppliedFirewallRevision

`func (o *HeartbeatRequestBody) SetAppliedFirewallRevision(v int64)`

SetAppliedFirewallRevision sets AppliedFirewallRevision field to given value.

### HasAppliedFirewallRevision

`func (o *HeartbeatRequestBody) HasAppliedFirewallRevision() bool`

HasAppliedFirewallRevision returns a boolean if a field has been set.

### GetAppliedMembershipDigest

`func (o *HeartbeatRequestBody) GetAppliedMembershipDigest() string`

GetAppliedMembershipDigest returns the AppliedMembershipDigest field if non-nil, zero value otherwise.

### GetAppliedMembershipDigestOk

`func (o *HeartbeatRequestBody) GetAppliedMembershipDigestOk() (*string, bool)`

GetAppliedMembershipDigestOk returns a tuple with the AppliedMembershipDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppliedMembershipDigest

`func (o *HeartbeatRequestBody) SetAppliedMembershipDigest(v string)`

SetAppliedMembershipDigest sets AppliedMembershipDigest field to given value.

### HasAppliedMembershipDigest

`func (o *HeartbeatRequestBody) HasAppliedMembershipDigest() bool`

HasAppliedMembershipDigest returns a boolean if a field has been set.

### GetAppliedMembershipRevision

`func (o *HeartbeatRequestBody) GetAppliedMembershipRevision() int64`

GetAppliedMembershipRevision returns the AppliedMembershipRevision field if non-nil, zero value otherwise.

### GetAppliedMembershipRevisionOk

`func (o *HeartbeatRequestBody) GetAppliedMembershipRevisionOk() (*int64, bool)`

GetAppliedMembershipRevisionOk returns a tuple with the AppliedMembershipRevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppliedMembershipRevision

`func (o *HeartbeatRequestBody) SetAppliedMembershipRevision(v int64)`

SetAppliedMembershipRevision sets AppliedMembershipRevision field to given value.

### HasAppliedMembershipRevision

`func (o *HeartbeatRequestBody) HasAppliedMembershipRevision() bool`

HasAppliedMembershipRevision returns a boolean if a field has been set.

### GetBack

`func (o *HeartbeatRequestBody) GetBack() bool`

GetBack returns the Back field if non-nil, zero value otherwise.

### GetBackOk

`func (o *HeartbeatRequestBody) GetBackOk() (*bool, bool)`

GetBackOk returns a tuple with the Back field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBack

`func (o *HeartbeatRequestBody) SetBack(v bool)`

SetBack sets Back field to given value.

### HasBack

`func (o *HeartbeatRequestBody) HasBack() bool`

HasBack returns a boolean if a field has been set.

### GetDhcpDetail

`func (o *HeartbeatRequestBody) GetDhcpDetail() string`

GetDhcpDetail returns the DhcpDetail field if non-nil, zero value otherwise.

### GetDhcpDetailOk

`func (o *HeartbeatRequestBody) GetDhcpDetailOk() (*string, bool)`

GetDhcpDetailOk returns a tuple with the DhcpDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpDetail

`func (o *HeartbeatRequestBody) SetDhcpDetail(v string)`

SetDhcpDetail sets DhcpDetail field to given value.

### HasDhcpDetail

`func (o *HeartbeatRequestBody) HasDhcpDetail() bool`

HasDhcpDetail returns a boolean if a field has been set.

### GetDhcpHaPartnerUnreachable

`func (o *HeartbeatRequestBody) GetDhcpHaPartnerUnreachable() bool`

GetDhcpHaPartnerUnreachable returns the DhcpHaPartnerUnreachable field if non-nil, zero value otherwise.

### GetDhcpHaPartnerUnreachableOk

`func (o *HeartbeatRequestBody) GetDhcpHaPartnerUnreachableOk() (*bool, bool)`

GetDhcpHaPartnerUnreachableOk returns a tuple with the DhcpHaPartnerUnreachable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpHaPartnerUnreachable

`func (o *HeartbeatRequestBody) SetDhcpHaPartnerUnreachable(v bool)`

SetDhcpHaPartnerUnreachable sets DhcpHaPartnerUnreachable field to given value.

### HasDhcpHaPartnerUnreachable

`func (o *HeartbeatRequestBody) HasDhcpHaPartnerUnreachable() bool`

HasDhcpHaPartnerUnreachable returns a boolean if a field has been set.

### GetDhcpHaState

`func (o *HeartbeatRequestBody) GetDhcpHaState() string`

GetDhcpHaState returns the DhcpHaState field if non-nil, zero value otherwise.

### GetDhcpHaStateOk

`func (o *HeartbeatRequestBody) GetDhcpHaStateOk() (*string, bool)`

GetDhcpHaStateOk returns a tuple with the DhcpHaState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpHaState

`func (o *HeartbeatRequestBody) SetDhcpHaState(v string)`

SetDhcpHaState sets DhcpHaState field to given value.

### HasDhcpHaState

`func (o *HeartbeatRequestBody) HasDhcpHaState() bool`

HasDhcpHaState returns a boolean if a field has been set.

### GetDhcpStatus

`func (o *HeartbeatRequestBody) GetDhcpStatus() string`

GetDhcpStatus returns the DhcpStatus field if non-nil, zero value otherwise.

### GetDhcpStatusOk

`func (o *HeartbeatRequestBody) GetDhcpStatusOk() (*string, bool)`

GetDhcpStatusOk returns a tuple with the DhcpStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDhcpStatus

`func (o *HeartbeatRequestBody) SetDhcpStatus(v string)`

SetDhcpStatus sets DhcpStatus field to given value.

### HasDhcpStatus

`func (o *HeartbeatRequestBody) HasDhcpStatus() bool`

HasDhcpStatus returns a boolean if a field has been set.

### GetObservedAddresses

`func (o *HeartbeatRequestBody) GetObservedAddresses() []string`

GetObservedAddresses returns the ObservedAddresses field if non-nil, zero value otherwise.

### GetObservedAddressesOk

`func (o *HeartbeatRequestBody) GetObservedAddressesOk() (*[]string, bool)`

GetObservedAddressesOk returns a tuple with the ObservedAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedAddresses

`func (o *HeartbeatRequestBody) SetObservedAddresses(v []string)`

SetObservedAddresses sets ObservedAddresses field to given value.

### HasObservedAddresses

`func (o *HeartbeatRequestBody) HasObservedAddresses() bool`

HasObservedAddresses returns a boolean if a field has been set.

### SetObservedAddressesNil

`func (o *HeartbeatRequestBody) SetObservedAddressesNil(b bool)`

 SetObservedAddressesNil sets the value for ObservedAddresses to be an explicit nil

### UnsetObservedAddresses
`func (o *HeartbeatRequestBody) UnsetObservedAddresses()`

UnsetObservedAddresses ensures that no value is present for ObservedAddresses, not even an explicit nil
### GetObservedCluster

`func (o *HeartbeatRequestBody) GetObservedCluster() string`

GetObservedCluster returns the ObservedCluster field if non-nil, zero value otherwise.

### GetObservedClusterOk

`func (o *HeartbeatRequestBody) GetObservedClusterOk() (*string, bool)`

GetObservedClusterOk returns a tuple with the ObservedCluster field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedCluster

`func (o *HeartbeatRequestBody) SetObservedCluster(v string)`

SetObservedCluster sets ObservedCluster field to given value.

### HasObservedCluster

`func (o *HeartbeatRequestBody) HasObservedCluster() bool`

HasObservedCluster returns a boolean if a field has been set.

### GetObservedClusterConfig

`func (o *HeartbeatRequestBody) GetObservedClusterConfig() bool`

GetObservedClusterConfig returns the ObservedClusterConfig field if non-nil, zero value otherwise.

### GetObservedClusterConfigOk

`func (o *HeartbeatRequestBody) GetObservedClusterConfigOk() (*bool, bool)`

GetObservedClusterConfigOk returns a tuple with the ObservedClusterConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedClusterConfig

`func (o *HeartbeatRequestBody) SetObservedClusterConfig(v bool)`

SetObservedClusterConfig sets ObservedClusterConfig field to given value.

### HasObservedClusterConfig

`func (o *HeartbeatRequestBody) HasObservedClusterConfig() bool`

HasObservedClusterConfig returns a boolean if a field has been set.

### GetObservedClusterSecrets

`func (o *HeartbeatRequestBody) GetObservedClusterSecrets() int64`

GetObservedClusterSecrets returns the ObservedClusterSecrets field if non-nil, zero value otherwise.

### GetObservedClusterSecretsOk

`func (o *HeartbeatRequestBody) GetObservedClusterSecretsOk() (*int64, bool)`

GetObservedClusterSecretsOk returns a tuple with the ObservedClusterSecrets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedClusterSecrets

`func (o *HeartbeatRequestBody) SetObservedClusterSecrets(v int64)`

SetObservedClusterSecrets sets ObservedClusterSecrets field to given value.

### HasObservedClusterSecrets

`func (o *HeartbeatRequestBody) HasObservedClusterSecrets() bool`

HasObservedClusterSecrets returns a boolean if a field has been set.

### GetObservedFingerprint

`func (o *HeartbeatRequestBody) GetObservedFingerprint() string`

GetObservedFingerprint returns the ObservedFingerprint field if non-nil, zero value otherwise.

### GetObservedFingerprintOk

`func (o *HeartbeatRequestBody) GetObservedFingerprintOk() (*string, bool)`

GetObservedFingerprintOk returns a tuple with the ObservedFingerprint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedFingerprint

`func (o *HeartbeatRequestBody) SetObservedFingerprint(v string)`

SetObservedFingerprint sets ObservedFingerprint field to given value.

### HasObservedFingerprint

`func (o *HeartbeatRequestBody) HasObservedFingerprint() bool`

HasObservedFingerprint returns a boolean if a field has been set.

### GetObservedGuests

`func (o *HeartbeatRequestBody) GetObservedGuests() int64`

GetObservedGuests returns the ObservedGuests field if non-nil, zero value otherwise.

### GetObservedGuestsOk

`func (o *HeartbeatRequestBody) GetObservedGuestsOk() (*int64, bool)`

GetObservedGuestsOk returns a tuple with the ObservedGuests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedGuests

`func (o *HeartbeatRequestBody) SetObservedGuests(v int64)`

SetObservedGuests sets ObservedGuests field to given value.

### HasObservedGuests

`func (o *HeartbeatRequestBody) HasObservedGuests() bool`

HasObservedGuests returns a boolean if a field has been set.

### GetObservedHostKeys

`func (o *HeartbeatRequestBody) GetObservedHostKeys() []string`

GetObservedHostKeys returns the ObservedHostKeys field if non-nil, zero value otherwise.

### GetObservedHostKeysOk

`func (o *HeartbeatRequestBody) GetObservedHostKeysOk() (*[]string, bool)`

GetObservedHostKeysOk returns a tuple with the ObservedHostKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedHostKeys

`func (o *HeartbeatRequestBody) SetObservedHostKeys(v []string)`

SetObservedHostKeys sets ObservedHostKeys field to given value.

### HasObservedHostKeys

`func (o *HeartbeatRequestBody) HasObservedHostKeys() bool`

HasObservedHostKeys returns a boolean if a field has been set.

### SetObservedHostKeysNil

`func (o *HeartbeatRequestBody) SetObservedHostKeysNil(b bool)`

 SetObservedHostKeysNil sets the value for ObservedHostKeys to be an explicit nil

### UnsetObservedHostKeys
`func (o *HeartbeatRequestBody) UnsetObservedHostKeys()`

UnsetObservedHostKeys ensures that no value is present for ObservedHostKeys, not even an explicit nil
### GetObservedMembers

`func (o *HeartbeatRequestBody) GetObservedMembers() []string`

GetObservedMembers returns the ObservedMembers field if non-nil, zero value otherwise.

### GetObservedMembersOk

`func (o *HeartbeatRequestBody) GetObservedMembersOk() (*[]string, bool)`

GetObservedMembersOk returns a tuple with the ObservedMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedMembers

`func (o *HeartbeatRequestBody) SetObservedMembers(v []string)`

SetObservedMembers sets ObservedMembers field to given value.

### HasObservedMembers

`func (o *HeartbeatRequestBody) HasObservedMembers() bool`

HasObservedMembers returns a boolean if a field has been set.

### SetObservedMembersNil

`func (o *HeartbeatRequestBody) SetObservedMembersNil(b bool)`

 SetObservedMembersNil sets the value for ObservedMembers to be an explicit nil

### UnsetObservedMembers
`func (o *HeartbeatRequestBody) UnsetObservedMembers()`

UnsetObservedMembers ensures that no value is present for ObservedMembers, not even an explicit nil
### GetObservedNode

`func (o *HeartbeatRequestBody) GetObservedNode() string`

GetObservedNode returns the ObservedNode field if non-nil, zero value otherwise.

### GetObservedNodeOk

`func (o *HeartbeatRequestBody) GetObservedNodeOk() (*string, bool)`

GetObservedNodeOk returns a tuple with the ObservedNode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedNode

`func (o *HeartbeatRequestBody) SetObservedNode(v string)`

SetObservedNode sets ObservedNode field to given value.

### HasObservedNode

`func (o *HeartbeatRequestBody) HasObservedNode() bool`

HasObservedNode returns a boolean if a field has been set.

### GetObservedQuorate

`func (o *HeartbeatRequestBody) GetObservedQuorate() bool`

GetObservedQuorate returns the ObservedQuorate field if non-nil, zero value otherwise.

### GetObservedQuorateOk

`func (o *HeartbeatRequestBody) GetObservedQuorateOk() (*bool, bool)`

GetObservedQuorateOk returns a tuple with the ObservedQuorate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedQuorate

`func (o *HeartbeatRequestBody) SetObservedQuorate(v bool)`

SetObservedQuorate sets ObservedQuorate field to given value.

### HasObservedQuorate

`func (o *HeartbeatRequestBody) HasObservedQuorate() bool`

HasObservedQuorate returns a boolean if a field has been set.

### GetObservedRootKey

`func (o *HeartbeatRequestBody) GetObservedRootKey() string`

GetObservedRootKey returns the ObservedRootKey field if non-nil, zero value otherwise.

### GetObservedRootKeyOk

`func (o *HeartbeatRequestBody) GetObservedRootKeyOk() (*string, bool)`

GetObservedRootKeyOk returns a tuple with the ObservedRootKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedRootKey

`func (o *HeartbeatRequestBody) SetObservedRootKey(v string)`

SetObservedRootKey sets ObservedRootKey field to given value.

### HasObservedRootKey

`func (o *HeartbeatRequestBody) HasObservedRootKey() bool`

HasObservedRootKey returns a boolean if a field has been set.

### GetUnavailableForSeconds

`func (o *HeartbeatRequestBody) GetUnavailableForSeconds() int64`

GetUnavailableForSeconds returns the UnavailableForSeconds field if non-nil, zero value otherwise.

### GetUnavailableForSecondsOk

`func (o *HeartbeatRequestBody) GetUnavailableForSecondsOk() (*int64, bool)`

GetUnavailableForSecondsOk returns a tuple with the UnavailableForSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnavailableForSeconds

`func (o *HeartbeatRequestBody) SetUnavailableForSeconds(v int64)`

SetUnavailableForSeconds sets UnavailableForSeconds field to given value.

### HasUnavailableForSeconds

`func (o *HeartbeatRequestBody) HasUnavailableForSeconds() bool`

HasUnavailableForSeconds returns a boolean if a field has been set.

### GetUnavailableReason

`func (o *HeartbeatRequestBody) GetUnavailableReason() string`

GetUnavailableReason returns the UnavailableReason field if non-nil, zero value otherwise.

### GetUnavailableReasonOk

`func (o *HeartbeatRequestBody) GetUnavailableReasonOk() (*string, bool)`

GetUnavailableReasonOk returns a tuple with the UnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnavailableReason

`func (o *HeartbeatRequestBody) SetUnavailableReason(v string)`

SetUnavailableReason sets UnavailableReason field to given value.

### HasUnavailableReason

`func (o *HeartbeatRequestBody) HasUnavailableReason() bool`

HasUnavailableReason returns a boolean if a field has been set.

### GetWaitSeconds

`func (o *HeartbeatRequestBody) GetWaitSeconds() int64`

GetWaitSeconds returns the WaitSeconds field if non-nil, zero value otherwise.

### GetWaitSecondsOk

`func (o *HeartbeatRequestBody) GetWaitSecondsOk() (*int64, bool)`

GetWaitSecondsOk returns a tuple with the WaitSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitSeconds

`func (o *HeartbeatRequestBody) SetWaitSeconds(v int64)`

SetWaitSeconds sets WaitSeconds field to given value.

### HasWaitSeconds

`func (o *HeartbeatRequestBody) HasWaitSeconds() bool`

HasWaitSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


