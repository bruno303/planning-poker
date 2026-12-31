/** @type {import('dependency-cruiser').IConfiguration} */
module.exports = {
  forbidden: [
    {
      name: 'no-circular',
      comment: 'Source files must not form circular dependencies.',
      severity: 'error',
      from: {},
      to: { circular: true },
    },
    {
      name: 'not-to-unresolvable',
      comment: 'Imports must resolve to an existing module.',
      severity: 'error',
      from: {},
      to: { couldNotResolve: true },
    },
    {
      name: 'no-orphans',
      comment: 'Source files must be reachable from the application.',
      severity: 'error',
      from: {
        orphan: true,
        pathNot: [
          '^src/app/layout\\.tsx$',
          '^src/app/page\\.tsx$',
          '^src/app/.*/page\\.tsx$',
          '^src/app/.*/route\\.ts$',
          '\\.d\\.ts$',
        ],
      },
      to: {},
    },
    {
      name: 'lib-is-leaf',
      comment: 'src/lib is the shared leaf layer and must not import other source layers.',
      severity: 'error',
      from: { path: '^src/lib/' },
      to: { path: '^src/', pathNot: '^src/lib/' },
    },
    {
      name: 'protocol-is-leaf',
      comment: 'The protocol layer may only depend on itself and src/lib.',
      severity: 'error',
      from: { path: '^src/components/messages/' },
      to: { path: '^src/', pathNot: '^src/(components/messages|lib)/' },
    },
    {
      name: 'context-dependencies',
      comment: 'Context providers may only depend on themselves and src/lib.',
      severity: 'error',
      from: { path: '^src/context/' },
      to: { path: '^src/', pathNot: '^src/(context|lib)/' },
    },
    {
      name: 'hooks-dependencies',
      comment: 'Hooks may depend on hooks, context, protocol, and lib.',
      severity: 'error',
      from: { path: '^src/hooks/' },
      to: {
        path: '^src/',
        pathNot: '^src/(hooks|context|lib|components/messages)/',
      },
    },
    {
      name: 'components-dependencies',
      comment: 'Components may not depend on Next.js routes under src/app.',
      severity: 'error',
      from: { path: '^src/components/', pathNot: '^src/components/messages/' },
      to: { path: '^src/', pathNot: '^src/(components|context|hooks|lib)/' },
    },
    {
      name: 'api-routes-dependencies',
      comment:
        'Server route handlers may only depend on other API routes and src/lib.',
      severity: 'error',
      from: { path: '^src/app/api/' },
      to: { path: '^src/', pathNot: '^src/(app/api|lib)/' },
    },
    {
      name: 'server-only-imports',
      comment:
        'Only server route handlers may import server-only Next.js modules.',
      severity: 'error',
      from: { path: '^src/', pathNot: '^src/app/api/' },
      to: { path: '^node_modules/(next/server|server-only)(/|\\.js$)' },
    },
    {
      name: 'node-builtins-server-only',
      comment: 'Only server route handlers may import Node.js built-ins.',
      severity: 'error',
      from: { path: '^src/', pathNot: '^src/app/api/' },
      to: { dependencyTypes: ['core'] },
    },
  ],
  options: {
    doNotFollow: {
      path: 'node_modules',
    },
    tsConfig: {
      fileName: 'tsconfig.json',
    },
    tsPreCompilationDeps: true,
    exclude: {
      path: '(^|/)e2e/|\\.test\\.(ts|tsx)$',
    },
    reporterOptions: {
      text: {
        highlightFocused: true,
      },
    },
  },
};
