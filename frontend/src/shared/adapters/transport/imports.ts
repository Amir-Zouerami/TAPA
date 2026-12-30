import type { WorkspaceTransport } from '@/shared/ports/transport';

import { mapRequest } from '../mappers/request';
import { mapSnapshot, mapCollection } from '../mappers/workspace';
import * as HostService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/hostservice';
import * as StreamService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/streamservice';
import * as ImportExportService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/importexportservice';
import * as WorkspaceDataService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/workspacedataservice';

/**
 * Importers, exporters and archive/backup operations. Imports return the
 * resulting entities; they never touch UI state.
 */
export const importsTransport: Pick<
  WorkspaceTransport,
  | 'importCurl'
  | 'importOpenApiFile'
  | 'importOpenApiUrl'
  | 'importPostmanV21'
  | 'importBrunoFile'
  | 'importHarFile'
  | 'importTapaArchiveFile'
  | 'importWsdlFile'
  | 'importWsdlUrl'
  | 'importInsomniaV4'
  | 'importTapaArchive'
  | 'exportCollectionOpenApi'
  | 'exportCollectionPostman'
  | 'exportCollectionOpenApiYaml'
  | 'exportDatabaseBackup'
  | 'restoreDatabaseBackup'
  | 'exportSecretsToFile'
  | 'openDataFolder'
  | 'exportTapaArchive'
  | 'clearExternalSecretCache'
  | 'importCapturedTraffic'
> = {
  async importCurl(curlCmd) {
    return mapRequest(await ImportExportService.ImportCURL(curlCmd));
  },

  async importOpenApiFile(rawSpec, sourceName) {
    return mapCollection(
      await ImportExportService.ImportOpenAPIFile(rawSpec, sourceName),
    );
  },

  async importOpenApiUrl(specUrl) {
    return mapCollection(await ImportExportService.ImportOpenAPIURL(specUrl));
  },

  async importPostmanV21(rawJson) {
    return mapCollection(await ImportExportService.ImportPostmanV21(rawJson));
  },

  async importBrunoFile(raw, fileName) {
    return mapRequest(await ImportExportService.ImportBrunoFile(raw, fileName));
  },

  async importHarFile(rawJson) {
    return mapCollection(await ImportExportService.ImportHARFile(rawJson));
  },

  async importTapaArchiveFile(path) {
    return mapSnapshot(await ImportExportService.ImportTapaArchiveFile(path));
  },

  async importWsdlFile(rawWsdl, sourceName) {
    return mapCollection(
      await ImportExportService.ImportWSDLFile(rawWsdl, sourceName),
    );
  },

  async importWsdlUrl(wsdlUrl) {
    return mapCollection(await ImportExportService.ImportWSDLURL(wsdlUrl));
  },

  async importInsomniaV4(rawJson) {
    return mapCollection(await ImportExportService.ImportInsomniaV4(rawJson));
  },

  async importTapaArchive(rawJson) {
    return mapSnapshot(await ImportExportService.ImportTapaArchive(rawJson));
  },

  exportCollectionOpenApi(collectionId) {
    return ImportExportService.ExportCollectionOpenAPI(collectionId);
  },

  exportCollectionPostman(collectionId) {
    return ImportExportService.ExportCollectionPostman(collectionId);
  },

  exportCollectionOpenApiYaml(collectionId) {
    return ImportExportService.ExportCollectionOpenAPIYAML(collectionId);
  },

  exportDatabaseBackup() {
    return WorkspaceDataService.ExportDatabaseBackup();
  },

  async restoreDatabaseBackup() {
    const r = await WorkspaceDataService.RestoreDatabaseBackup();
    return { staged: r.staged, file: r.file ?? '' };
  },

  async exportSecretsToFile() {
    const r = await ImportExportService.ExportSecretsToFile();
    return { path: r.path ?? '', count: r.count, missing: r.missing };
  },

  async openDataFolder() {
    await HostService.OpenDataFolder();
  },

  exportTapaArchive() {
    return ImportExportService.ExportTapaArchive();
  },

  async clearExternalSecretCache() {
    await WorkspaceDataService.ClearExternalSecretCache();
  },

  importCapturedTraffic(entryIds, collectionId) {
    return StreamService.ImportCapturedTraffic(entryIds, collectionId);
  },
};
