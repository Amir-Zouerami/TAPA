import type { HttpRequest } from '@/shared/types/domain';
import { KeyValueTable } from '@/shared/ui/KeyValueTable';
import { syncQueryParamsToUrl } from '@/shared/lib/urlParams';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { sectionHeading } from './styles';

/** Query and path parameter tables; query edits are mirrored into the URL. */
export function ParamsTab({ request }: { request: HttpRequest }) {
  const updateActiveRequest = useWorkspaceStore((s) => s.updateActiveRequest);

  return (
    <div className="flex flex-col gap-4">
      <div>
        <h4 className={sectionHeading}>Query Parameters</h4>
        <KeyValueTable
          rows={request.queryParams}
          onChange={(queryParams) => {
            updateActiveRequest((prev) => ({
              ...prev,
              queryParams,
              url: syncQueryParamsToUrl(prev.url, queryParams),
            }));
          }}
          emptyLabel="No query parameters"
          collectionId={request.collectionId}
        />
      </div>

      <div>
        <h4 className={sectionHeading}>Path Parameters (:id / {'{id}'})</h4>
        <KeyValueTable
          rows={request.pathParams}
          onChange={(pathParams) => {
            updateActiveRequest((prev) => ({ ...prev, pathParams }));
          }}
          emptyLabel="No path parameters"
          collectionId={request.collectionId}
          allowSecretToggle
        />
      </div>
    </div>
  );
}
