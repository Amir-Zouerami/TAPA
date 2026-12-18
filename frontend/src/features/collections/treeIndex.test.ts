import { it, expect, describe } from 'vitest';

import type { Folder, HttpRequest } from '@/shared/types/domain';

import {
  getChildren,
  matchesQuery,
  buildTreeIndex,
  nextCollectionName,
  collectFolderSubtreeIds,
} from './treeIndex';

function folder(id: string, parentId?: string, collectionId = 'c1'): Folder {
  return {
    id,
    collectionId,
    parentId,
    name: id,
    sharedAuth: { type: 'inherit' },
    sharedHeaders: [],
    position: 0,
    updatedAt: '',
  };
}

function request(id: string, folderId?: string, name = id): HttpRequest {
  return {
    id,
    collectionId: 'c1',
    folderId,
    name,
    method: 'GET',
    url: `https://x.test/${id}`,
  } as HttpRequest;
}

describe('treeIndex', () => {
  it('buckets children by parent', () => {
    const index = buildTreeIndex(
      [folder('a'), folder('b', 'a')],
      [request('r1'), request('r2', 'a')],
    );

    expect(getChildren(index, 'c1').folders.map((f) => f.id)).toEqual(['a']);
    expect(getChildren(index, 'c1').requests.map((r) => r.id)).toEqual(['r1']);
    expect(getChildren(index, 'c1', 'a').folders.map((f) => f.id)).toEqual([
      'b',
    ]);
    expect(getChildren(index, 'nope').folders).toEqual([]);
  });

  it('collects nested folder ids', () => {
    const ids = collectFolderSubtreeIds(
      [folder('a'), folder('b', 'a'), folder('c', 'b'), folder('d')],
      'a',
    );

    expect(ids.sort()).toEqual(['a', 'b', 'c']);
  });

  it('matches name, url and method case-insensitively', () => {
    const req = request('abc', undefined, 'Login');

    expect(matchesQuery(req, '')).toBe(true);
    expect(matchesQuery(req, 'login')).toBe(true);
    expect(matchesQuery(req, 'x.test/abc')).toBe(true);
    expect(matchesQuery(req, 'get')).toBe(true);
    expect(matchesQuery(req, 'zzz')).toBe(false);
  });

  it('picks a collection name that is not taken', () => {
    expect(nextCollectionName(['Collection 2'])).toBe('Collection 3');
    expect(nextCollectionName(['A', 'Collection 2'])).toBe('Collection 3');
    expect(nextCollectionName([])).toBe('Collection 1');
  });
});
