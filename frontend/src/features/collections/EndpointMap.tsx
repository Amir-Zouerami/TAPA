import { Badge } from '@/shared/ui/Badge';
import { TreeRow } from '@/shared/ui/TreeRow';
import { MethodBadge } from '@/shared/ui/MethodBadge';
import type { Collection, HttpRequest } from '@/shared/types/domain';

interface EndpointMapProps {
  collections: Collection[];
  requests: HttpRequest[];
  onOpen: (req: HttpRequest) => void;
}

/** Card-per-request overview of every collection, filtered by the caller. */
export function EndpointMap({
  collections,
  requests,
  onOpen,
}: EndpointMapProps) {
  return (
    <div className="flex flex-col gap-3">
      {collections.map((col) => {
        const colReqs = requests.filter((r) => r.collectionId === col.id);

        return (
          <div
            key={col.id}
            className="rounded-lg border border-line bg-sunken/40 p-2.5"
          >
            <div className="mb-2 flex items-center justify-between">
              <span className="text-xs font-semibold text-ink">{col.name}</span>
              <Badge className="font-mono text-subtle">
                {colReqs.length} nodes
              </Badge>
            </div>

            <div className="grid grid-cols-1 gap-1.5">
              {colReqs.map((r) => (
                <TreeRow
                  key={r.id}
                  onClick={() => {
                    onOpen(r);
                  }}
                  className="flex flex-col gap-1 rounded-md border border-line bg-surface p-2 text-left transition hover:border-accent focus-visible:outline-2 focus-visible:outline-accent"
                >
                  <div className="flex items-center justify-between gap-2">
                    <MethodBadge method={r.method} compact />
                    <span className="truncate text-[11px] font-medium text-ink">
                      {r.name}
                    </span>
                  </div>
                  <span className="truncate font-mono text-[10px] text-subtle">
                    {r.url}
                  </span>
                </TreeRow>
              ))}
            </div>
          </div>
        );
      })}
    </div>
  );
}
