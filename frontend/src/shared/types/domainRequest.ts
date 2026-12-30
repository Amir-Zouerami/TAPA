/**
 * Single source of truth for supported HTTP verbs; the `HTTPMethod` union is
 * derived from it so validation code and the type can never drift apart.
 */
export const HTTP_METHODS = [
  'GET',
  'QUERY',
  'POST',
  'PUT',
  'PATCH',
  'DELETE',
  'OPTIONS',
  'HEAD',
] as const;

export type HTTPMethod = (typeof HTTP_METHODS)[number];

/**
 * Narrowing guard for untrusted strings (deep links, persisted drafts).
 */
export function isHttpMethod(value: string): value is HTTPMethod {
  return (HTTP_METHODS as readonly string[]).includes(value);
}

export type BodyFormat =
  | 'none'
  | 'json'
  | 'xml'
  | 'graphql'
  | 'form-data'
  | 'x-www-form-urlencoded'
  | 'raw'
  | 'binary';

export type AuthType =
  | 'inherit'
  | 'none'
  | 'bearer'
  | 'basic'
  | 'apikey'
  | 'oauth2'
  | 'digest'
  | 'awssigv4';

export interface KeyValue {
  id: string;
  key: string;
  value: string;
  enabled: boolean;
  isSecret?: boolean;
  description?: string;
}

export interface MultipartField {
  id: string;
  key: string;
  value: string;
  fieldType: 'text' | 'file';
  filePath?: string;
  contentType?: string;
  enabled: boolean;
}

export interface GraphQLBody {
  query: string;
  variables: string;
}

export interface AuthConfig {
  type: AuthType;
  bearerToken?: string;
  basicUsername?: string;
  basicPassword?: string;
  apiKeyName?: string;
  apiKeyValue?: string;
  apiKeyIn?: string;
  oauth2Token?: string;
  oauth2AuthUrl?: string;
  oauth2TokenUrl?: string;
  oauth2ClientId?: string;
  oauth2Secret?: string;
  oauth2Scope?: string;
  digestUsername?: string;
  digestPassword?: string;
  awsAccessKey?: string;
  awsSecretKey?: string;
  awsSessionToken?: string;
  awsRegion?: string;
  awsService?: string;
}

export interface HttpRequest {
  id: string;
  collectionId: string;
  folderId?: string;
  name: string;
  description?: string;
  method: HTTPMethod;
  url: string;
  queryParams: KeyValue[];
  pathParams: KeyValue[];
  headers: KeyValue[];
  cookies: KeyValue[];
  auth: AuthConfig;
  bodyFormat: BodyFormat;
  body: string;
  graphQL: GraphQLBody;
  formData: MultipartField[];
  binaryFilePath?: string;
  timeoutMs: number;
  followRedirects: boolean;
  maxRedirects: number;
  stripReferer: boolean;
  verifySsl: boolean;
  caCertPath?: string;
  clientCertPath?: string;
  clientKeyPath?: string;
  proxyUrl?: string;
  autoEncodeUrl: boolean;
  preferHttp3?: boolean;
  preRequestScript?: string;
  testScript?: string;
  position: number;
  lifecycleStatus?: string;
  schematicaEndpointId?: string;
  /** JSON Schema (as text) of the success response, from an imported OpenAPI document. */
  responseSchema?: string;
  updatedAt: string;
}

export interface TimingWaterfall {
  dnsLookupMs: number;
  tcpConnectMs: number;
  tlsHandshakeMs: number;
  ttfbMs: number;
  downloadMs: number;
  totalMs: number;
  /** True when every connection came from the pool, so DNS/TCP/TLS are zero by design. */
  connectionReused: boolean;
}

export interface RedirectHop {
  url: string;
  statusCode: number;
  durationMs: number;
}

export interface WireAudit {
  method: string;
  url: string;
  headers: KeyValue[];
  bodyPreview?: string;
}

export interface AssertionResult {
  name: string;
  passed: boolean;
  error?: string;
  /** The compared values as text, and a unified diff, when a comparison failed. */
  expected?: string;
  actual?: string;
  diff?: string;
}

export interface ScriptOutput {
  consoleLogs: string[];
  assertions: AssertionResult[];
  envUpdates?: Record<string, string>;
  scriptError?: string;
}

export interface ExecutionResult {
  statusCode: number;
  statusText: string;
  protocol: string;
  contentType: string;
  headers: KeyValue[];
  cookies: KeyValue[];
  body: string;
  bodyTruncated: boolean;
  sizeBytes: number;
  isBinary: boolean;
  bodyHexPreview?: string;
  timing: TimingWaterfall;
  redirectHops: RedirectHop[];
  wireAudit: WireAudit;
  /** The proxy this request went through (credentials hidden); empty when it connected directly. */
  proxyUsed?: string;
  scriptOutput: ScriptOutput;
  executedAt: string;
}

/** The request half of a saved example: what was sent to get the response. */
export interface ExampleRequest {
  method: string;
  url: string;
  headers: KeyValue[];
  body: string;
}

export interface RequestExample {
  id: string;
  requestId: string;
  name: string;
  statusCode: number;
  headers: KeyValue[];
  body: string;
  createdAt: string;
  /** The rest is a snapshot of the exchange when it was saved. Older examples lack it. */
  statusText?: string;
  protocol?: string;
  contentType?: string;
  cookies?: KeyValue[];
  sizeBytes?: number;
  durationMs?: number;
  request?: ExampleRequest;
}

export interface GraphQLFieldSummary {
  name: string;
  description?: string;
  args: string[];
  typeName: string;
}

export interface GraphQLTypeSummary {
  name: string;
  kind: string;
  fields: GraphQLFieldSummary[];
}

export interface GraphQLSchemaSummary {
  queryType: string;
  mutationType: string;
  types: GraphQLTypeSummary[];
}

export interface WorkspaceCookie {
  domain: string;
  path: string;
  name: string;
  value: string;
  expires: string;
  secure: boolean;
  httpOnly: boolean;
}
