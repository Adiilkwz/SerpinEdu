import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";

// ESLint rules of Next.js and TypeScript (NFR-MNT-05). Next.js 16 runs ESLint directly
// (`npm run lint`), not through `next lint`.
const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  // src/api/schema.d.ts is generated from openapi.yaml by `npm run api:types`.
  globalIgnores([".next/**", "out/**", "build/**", "next-env.d.ts", "src/api/schema.d.ts"]),
]);

export default eslintConfig;
