import { useMemo, useState } from 'react';

import { IconArrowLeft } from '@tabler/icons-react';
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { toast } from 'sonner';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import type { MaintenanceRunView } from '@/sdk';
import {
  fleetHivesListOptions,
  fleetMaintenanceRunsGetOptions,
  fleetMaintenanceRunsGetQueryKey,
  fleetMaintenanceRunsStopMutation,
} from '@/sdk/@tanstack/react-query.gen';
import { fleetMaintenanceRunsList } from '@/sdk/sdk.gen';

import { apiErrorMessage } from './api-error';
import { LoadError } from './drain';
import { NodeBadge, RunBadge } from './maintenance';
import { outcome, took } from './maintenance-format';
import { TaskLogs } from './task-logs';

const PAGE = 50;
const ANY = '__any__';
const NO_CLUSTER = '__none__';
const STATUSES = ['running', 'succeeded', 'failed', 'incomplete', 'expired', 'stopped'] as const;

function when(iso?: string): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleString(undefined, {
    weekday: 'short',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function TriggerBadge({ trigger }: { trigger?: string }) {
  if (trigger === 'one-off') return <Badge variant="secondary">one-off</Badge>;
  if (trigger === 'scheduled') return <Badge variant="outline">scheduled</Badge>;
  return <span className="text-muted-foreground">—</span>;
}

function clusterOf(r: MaintenanceRunView): string {
  if (r.standalone) return 'no cluster';
  return r.hive_name || '—';
}

/**
 * Every maintenance run, scheduled or manual, newest first. A row opens the
 * run's own page. Paged with the API's cursor, so a long history costs nothing
 * until someone scrolls back through it.
 */
export const MaintenanceLogs = () => {
  const navigate = useNavigate();
  const hives = useQuery(fleetHivesListOptions());
  const [cluster, setCluster] = useState(ANY);
  const [status, setStatus] = useState(ANY);

  const filters = useMemo(
    () => ({
      ...(cluster === NO_CLUSTER ? { standalone: true } : {}),
      ...(cluster !== ANY && cluster !== NO_CLUSTER ? { hive_id: cluster } : {}),
      ...(status !== ANY ? { status: status as (typeof STATUSES)[number] } : {}),
    }),
    [cluster, status],
  );

  const runs = useInfiniteQuery({
    queryKey: ['maintenance-logs', filters],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      const { data } = await fleetMaintenanceRunsList({
        query: {
          ...filters,
          summary: true,
          limit: PAGE,
          ...(pageParam ? { before: pageParam } : {}),
        },
        throwOnError: true,
      });
      return data;
    },
    getNextPageParam: (last) => last.next_before || undefined,
    // A running run's counts move; refresh while one is on screen.
    refetchInterval: (q) =>
      q.state.data?.pages.some((p) => (p.runs ?? []).some((r) => r?.status === 'running'))
        ? 15_000
        : false,
  });
  // The wire type allows null items (and a null list); neither is a run.
  const rows: MaintenanceRunView[] =
    runs.data?.pages.flatMap((p) => (p.runs ?? []).filter((r): r is MaintenanceRunView => !!r)) ??
    [];
  const clusterName = (v: string) =>
    v === ANY
      ? 'All clusters'
      : v === NO_CLUSTER
        ? 'No cluster'
        : (hives.data?.hives?.find((h) => h?.id === v)?.name ?? v);

  return (
    <div className="min-w-0 space-y-6 p-4 md:p-6">
      <div>
        <h1 className="font-heading text-2xl">Maintenance logs</h1>
        <p className="mt-1 max-w-3xl text-sm text-muted-foreground">
          Every maintenance run, scheduled or started by hand, newest first. Open one to see each
          hypervisor's turn and its upgrade log. Finished runs are kept for the retention period,
          except ones still needed to explain why a hypervisor is being skipped.
        </p>
      </div>

      <div className="flex flex-wrap items-end gap-3">
        <div className="space-y-1">
          <Label htmlFor="ml-cluster">Cluster</Label>
          <Select value={cluster} onValueChange={(v) => setCluster(v ?? ANY)}>
            <SelectTrigger id="ml-cluster" className="w-56">
              <SelectValue>{clusterName(cluster)}</SelectValue>
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ANY}>All clusters</SelectItem>
              {(hives.data?.hives ?? []).map((h) => (
                <SelectItem key={h.id} value={h.id}>
                  {h.name}
                </SelectItem>
              ))}
              <SelectItem value={NO_CLUSTER}>No cluster</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-1">
          <Label htmlFor="ml-status">Status</Label>
          <Select value={status} onValueChange={(v) => setStatus(v ?? ANY)}>
            <SelectTrigger id="ml-status" className="w-44">
              <SelectValue>{status === ANY ? 'Any status' : status}</SelectValue>
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ANY}>Any status</SelectItem>
              {STATUSES.map((s) => (
                <SelectItem key={s} value={s}>
                  {s}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>

      <Card className="min-w-0">
        <CardContent className="pt-6">
          {runs.error ? (
            <LoadError what="Maintenance runs" error={runs.error} />
          ) : runs.isLoading ? (
            <p className="text-sm text-muted-foreground">Loading…</p>
          ) : rows.length === 0 ? (
            <p className="text-sm text-muted-foreground">No runs match.</p>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Started</TableHead>
                    <TableHead>Cluster</TableHead>
                    <TableHead>Window</TableHead>
                    <TableHead>Trigger</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Result</TableHead>
                    <TableHead className="text-right">Took</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {rows.map((r) => (
                    <TableRow
                      key={r.id}
                      className="cursor-pointer"
                      tabIndex={0}
                      aria-label={`Open run ${r.schedule_name || r.id}`}
                      onClick={() => navigate(`/fleet/maintenance-logs/${r.id}`)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') navigate(`/fleet/maintenance-logs/${r.id}`);
                      }}
                    >
                      <TableCell className="tabular-nums">{when(r.started_at)}</TableCell>
                      <TableCell>{clusterOf(r)}</TableCell>
                      <TableCell className="break-words whitespace-normal">
                        {r.schedule_name || '—'}
                      </TableCell>
                      <TableCell>
                        <TriggerBadge trigger={r.trigger} />
                      </TableCell>
                      <TableCell>
                        <RunBadge status={r.status} />
                      </TableCell>
                      <TableCell className="text-sm whitespace-normal text-muted-foreground">
                        {outcome(r)}
                      </TableCell>
                      <TableCell className="text-right text-muted-foreground tabular-nums">
                        {r.status === 'running' ? 'running' : took(r.started_at, r.finished_at)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
          {runs.hasNextPage ? (
            <div className="mt-4 flex justify-center">
              <Button
                variant="outline"
                size="sm"
                disabled={runs.isFetchingNextPage}
                onClick={() => void runs.fetchNextPage()}
              >
                {runs.isFetchingNextPage ? 'Loading…' : 'Load older runs'}
              </Button>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
};

function Fact({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="text-sm break-words">{children}</dd>
    </div>
  );
}

function budget(r: MaintenanceRunView): string {
  const nodes = r.max_nodes_per_run ? `up to ${r.max_nodes_per_run} per run` : 'every hypervisor';
  const stop = r.maintenance_pct
    ? `carries on until more than ${r.maintenance_pct}% fail`
    : 'stops at the first failure';
  return `${nodes}; ${stop}`;
}

/** One run: what it was, how it went, and every hypervisor's turn with its log. */
export const MaintenanceLogDetail = () => {
  const { id = '' } = useParams();
  const qc = useQueryClient();
  const [openLog, setOpenLog] = useState<string | null>(null);
  const run = useQuery({
    ...fleetMaintenanceRunsGetOptions({ path: { id } }),
    refetchInterval: (q) => (q.state.data?.status === 'running' ? 10_000 : false),
  });
  const stop = useMutation({
    ...fleetMaintenanceRunsStopMutation(),
    onSuccess: () => {
      toast.success('The run stops once the hypervisor in progress is back.');
      void qc.invalidateQueries({ queryKey: fleetMaintenanceRunsGetQueryKey({ path: { id } }) });
    },
    onError: (e) => toast.error(apiErrorMessage(e, 'Could not stop the run')),
  });

  const back = (
    <Link
      to="/fleet/maintenance-logs"
      className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
    >
      <IconArrowLeft className="size-4" /> Maintenance logs
    </Link>
  );

  if (run.error) {
    return (
      <div className="space-y-4 p-4 md:p-6">
        {back}
        <LoadError what="This maintenance run" error={run.error} />
      </div>
    );
  }
  if (!run.data) {
    return (
      <div className="space-y-4 p-4 md:p-6">
        {back}
        <p className="text-sm text-muted-foreground">Loading…</p>
      </div>
    );
  }
  const r = run.data;
  const nodes = r.nodes ?? [];

  return (
    <div className="min-w-0 space-y-6 p-4 md:p-6">
      {back}
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h1 className="flex flex-wrap items-center gap-2 font-heading text-2xl">
            {r.schedule_name || 'Maintenance run'} <RunBadge status={r.status} />
            <TriggerBadge trigger={r.trigger} />
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">{outcome(r)}</p>
        </div>
        {r.status === 'running' && !r.stop_requested ? (
          <Button
            variant="outline"
            disabled={stop.isPending}
            onClick={() => stop.mutate({ path: { id: r.id } })}
          >
            Stop after the current hypervisor
          </Button>
        ) : null}
      </div>

      <Card className="min-w-0">
        <CardContent className="pt-6">
          <dl className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <Fact label="Cluster">{clusterOf(r)}</Fact>
            <Fact label="Window">
              {when(r.window_start)} – {when(r.window_end)}
            </Fact>
            <Fact label="Started">{when(r.started_at)}</Fact>
            <Fact label="Finished">
              {r.finished_at
                ? `${when(r.finished_at)} (${took(r.started_at, r.finished_at)})`
                : '—'}
            </Fact>
            <Fact label="Budget">{budget(r)}</Fact>
            <Fact label="Reboot">{r.reboot}</Fact>
          </dl>
          {r.error ? (
            <p className="mt-4 text-sm break-words whitespace-pre-wrap text-amber-500">{r.error}</p>
          ) : null}
        </CardContent>
      </Card>

      <Card className="min-w-0">
        <CardHeader>
          <CardTitle className="text-base">Hypervisors</CardTitle>
          <CardDescription>In the order the run took them.</CardDescription>
        </CardHeader>
        <CardContent>
          {nodes.length === 0 ? (
            <p className="text-sm text-muted-foreground">No hypervisors were in scope.</p>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Hypervisor</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Detail</TableHead>
                    <TableHead>Started</TableHead>
                    <TableHead className="text-right">Took</TableHead>
                    <TableHead className="text-right">Log</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {nodes.map((n) => (
                    <TableRow key={n.hypervisor_id}>
                      <TableCell className="font-mono text-sm">{n.name}</TableCell>
                      <TableCell>
                        <div className="flex flex-wrap items-center gap-1">
                          <NodeBadge status={n.status} step={n.step} />
                          {n.left_cordoned ? <Badge variant="outline">left cordoned</Badge> : null}
                        </div>
                      </TableCell>
                      <TableCell className="max-w-xl text-xs break-words whitespace-normal text-muted-foreground">
                        {n.reason || ''}
                      </TableCell>
                      <TableCell className="text-muted-foreground tabular-nums">
                        {when(n.started_at)}
                      </TableCell>
                      <TableCell className="text-right text-muted-foreground tabular-nums">
                        {took(n.started_at, n.finished_at)}
                      </TableCell>
                      <TableCell className="text-right">
                        {n.task_id ? (
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setOpenLog(openLog === n.task_id ? null : n.task_id!)}
                          >
                            {openLog === n.task_id ? 'Hide log' : 'View log'}
                          </Button>
                        ) : null}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
          {openLog ? (
            <div className="mt-4">
              <TaskLogs taskId={openLog} onClose={() => setOpenLog(null)} />
            </div>
          ) : null}
        </CardContent>
      </Card>

      <GuestMoves nodes={nodes} />
    </div>
  );
};

/** Every guest moved for the run, out before each upgrade and back after. */
function GuestMoves({ nodes }: { nodes: NonNullable<MaintenanceRunView['nodes']> }) {
  const moves = nodes.flatMap((n) => (n?.migrations ?? []).map((m) => ({ node: n!.name, ...m })));
  if (moves.length === 0) return null;
  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle className="text-base">Guests moved</CardTitle>
        <CardDescription>
          Out before each hypervisor was upgraded, and back after. A guest that could not go back is
          still running where it was moved to.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <div className="overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>For</TableHead>
                <TableHead>Guest</TableHead>
                <TableHead>Move</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Detail</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {moves.map((m, i) => (
                <TableRow key={`${m.node}-${m.vmid}-${m.direction}-${i}`}>
                  <TableCell className="font-mono text-sm">{m.node}</TableCell>
                  <TableCell>
                    {m.name ? `${m.name} ` : ''}
                    <span className="text-muted-foreground">({m.vmid})</span>
                  </TableCell>
                  <TableCell className="text-sm">
                    {m.direction === 'back' ? 'back ' : 'out '}
                    <span className="font-mono text-xs">
                      {m.from || '?'} → {m.to || '?'}
                    </span>
                  </TableCell>
                  <TableCell>
                    <MoveBadge status={m.status} />
                  </TableCell>
                  <TableCell className="max-w-xl text-xs break-words whitespace-normal text-muted-foreground">
                    {m.reason || ''}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      </CardContent>
    </Card>
  );
}

function MoveBadge({ status }: { status: string }) {
  if (status === 'moved') return <Badge variant="outline">moved</Badge>;
  if (status === 'failed') return <Badge variant="destructive">failed</Badge>;
  if (status === 'refused') return <Badge variant="secondary">not moved</Badge>;
  return <Badge variant="secondary">{status}</Badge>;
}
