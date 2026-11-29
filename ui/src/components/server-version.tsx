import { useQuery } from '@tanstack/react-query';

import { versionGetOptions } from '@/sdk/@tanstack/react-query.gen';

/**
 * The control plane's build, under Sign out.
 *
 * So an operator comparing what the fleet runs against what the server runs, or
 * filing a bug, can read it without shelling into the container. Renders
 * nothing until it loads or if it fails: a missing version is not worth an error
 * in the sidebar of every page.
 */
export function ServerVersion() {
  const { data } = useQuery({ ...versionGetOptions(), staleTime: 5 * 60 * 1000 });
  if (!data?.version) return null;
  // A source build's version already carries the commit (dev-<sha>); say it once.
  const showCommit = data.commit && data.commit !== 'none' && !data.version.includes(data.commit);
  const label = showCommit ? `${data.version} · ${data.commit}` : data.version;
  return (
    <p
      className="mt-1 truncate text-center text-xs text-muted-foreground group-data-[collapsible=icon]:hidden"
      title={`version ${data.version}, commit ${data.commit}, built ${data.date}`}
      data-testid="server-version"
    >
      {label}
    </p>
  );
}
