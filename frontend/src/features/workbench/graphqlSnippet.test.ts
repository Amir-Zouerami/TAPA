import { it, expect } from 'vitest';

import { isLeafType, baseTypeName, buildOperationStub } from './graphqlSnippet';

const schema = {
  queryType: 'Query',
  mutationType: '',
  types: [
    { name: 'Color', kind: 'ENUM', fields: [] },
    { name: 'User', kind: 'OBJECT', fields: [] },
  ],
};

it('unwraps list and non-null markers', () => {
  expect(baseTypeName('[User!]!')).toBe('User');
});

it('uses the type kind to decide leaf-ness', () => {
  expect(isLeafType('Color', schema)).toBe(true);
  expect(isLeafType('[User]', schema)).toBe(false);
  expect(isLeafType('String!', schema)).toBe(true);
});

it('builds stubs with args and selection', () => {
  const stub = buildOperationStub(
    { name: 'user', args: ['id: ID!'], typeName: 'User' },
    'query',
    schema,
  );

  expect(stub).toBe('query {\n  user(id: null) {\n    __typename\n  }\n}');
});
