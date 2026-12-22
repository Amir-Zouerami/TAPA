import type { HTTPMethod } from '@/shared/types/domain';

/** Collection id seeded by the backend; used when the workspace has none. */
export const STARTER_COLLECTION_ID = 'col-starter';

/** Methods a deep link may request; anything else falls back to GET. */
export const HTTP_METHODS: readonly HTTPMethod[] = [
  'GET',
  'QUERY',
  'POST',
  'PUT',
  'PATCH',
  'DELETE',
  'HEAD',
  'OPTIONS',
];

/** Length of the random suffix appended to ids of requests made by deep links. */
export const DEEP_LINK_ID_SUFFIX_LENGTH = 6;
