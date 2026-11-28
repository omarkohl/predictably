/** @type {import('dependency-cruiser').IConfiguration} */
module.exports = {
  forbidden: [
    {
      name: "web-domain-stays-pure",
      comment:
        "src/domain is pure: it may import only src/domain and decimal.js, never React, components or API code. See docs/dev/engineering-principles.md §3.",
      severity: "error",
      from: { path: "^src/domain/", pathNot: "\\.test\\.ts$" },
      to: { pathNot: ["^src/domain/", "^node_modules/decimal\\.js/"] },
    },
    {
      name: "no-circular",
      comment:
        "Import cycles make modules hard to test and to load. Move the shared part into its own module.",
      severity: "error",
      from: {},
      to: { circular: true },
    },
  ],
  options: {
    doNotFollow: { path: "node_modules" },
    tsConfig: { fileName: "tsconfig.app.json" },
    tsPreCompilationDeps: true,
    enhancedResolveOptions: {
      exportsFields: ["exports"],
      conditionNames: ["import", "require", "node", "default", "types"],
    },
  },
};
