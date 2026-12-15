import type { WorkspaceTransport } from '@/shared/ports/transport';

import { mapSnapshot, mapGraphQlSchema } from '../mappers/workspace';
import * as ExecutionService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/executionservice';
import {
  toWailsRequest,
  mapExecutionResult,
  mapResolvedVariable,
  mapCollectionRunReport,
} from '../mappers/request';
import * as WorkspaceDataService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/workspacedataservice';

/**
 * Request execution, templating and tooling calls: everything that runs or
 * transforms a request without persisting workspace entities.
 */
export const requestsTransport: Pick<
  WorkspaceTransport,
  | 'getWorkspaceSnapshot'
  | 'executeRequest'
  | 'saveResponseToFile'
  | 'saveTextFile'
  | 'cancelExecution'
  | 'runCollection'
  | 'inspectTemplateVariables'
  | 'filterResponseJson'
  | 'filterResponseJsonByExecution'
  | 'prettyFormatJson'
  | 'generateCode'
  | 'introspectGraphql'
  | 'startOAuth2Pkce'
> = {
  async getWorkspaceSnapshot() {
    return mapSnapshot(await WorkspaceDataService.GetWorkspaceSnapshot());
  },

  saveResponseToFile(executedAt, suggestedName) {
    return ExecutionService.SaveResponseToFile(executedAt, suggestedName);
  },

  saveTextFile(suggestedName, content) {
    return ExecutionService.SaveTextFile(suggestedName, content);
  },

  async executeRequest(req, activeEnvId, executionId) {
    const res = await ExecutionService.ExecuteRequest(
      toWailsRequest(req),
      activeEnvId,
      executionId,
    );

    return mapExecutionResult(res);
  },

  cancelExecution(executionId) {
    return ExecutionService.CancelExecution(executionId);
  },

  async runCollection(collectionId, environmentId, runId, data) {
    return mapCollectionRunReport(
      data
        ? await ExecutionService.RunCollectionWithData(
            collectionId,
            environmentId,
            runId,
            data,
          )
        : await ExecutionService.RunCollectionWithID(
            collectionId,
            environmentId,
            runId,
          ),
    );
  },

  async inspectTemplateVariables(input, collectionId, environmentId) {
    const vars = await ExecutionService.InspectTemplateVariables(
      input,
      collectionId,
      environmentId,
    );

    return vars.map(mapResolvedVariable);
  },

  filterResponseJson(rawJson, queryExpr) {
    return ExecutionService.FilterResponseJSON(rawJson, queryExpr);
  },

  filterResponseJsonByExecution(executedAt, queryExpr) {
    return ExecutionService.FilterResponseJSONByExecution(
      executedAt,
      queryExpr,
    );
  },

  prettyFormatJson(raw) {
    return ExecutionService.PrettyFormatJSON(raw);
  },

  generateCode(target, req, environmentId) {
    return ExecutionService.GenerateCode(
      target,
      toWailsRequest(req),
      environmentId,
    );
  },

  async introspectGraphql(req, activeEnvId) {
    return mapGraphQlSchema(
      await ExecutionService.IntrospectGraphQL(
        toWailsRequest(req),
        activeEnvId,
      ),
    );
  },

  startOAuth2Pkce(
    collectionId,
    activeEnvId,
    authUrl,
    tokenUrl,
    clientId,
    clientSecret,
    scope,
  ) {
    return ExecutionService.StartOAuth2PKCE(
      collectionId,
      activeEnvId,
      authUrl,
      tokenUrl,
      clientId,
      clientSecret,
      scope,
    );
  },
};
