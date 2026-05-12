import { dirname } from "path";
import { fileURLToPath } from "url";
import { FlatCompat } from "@eslint/eslintrc";

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);

const compat = new FlatCompat({
  baseDirectory: __dirname,
});

// Base config (Next.js recommended)
const eslintConfig = [
  ...compat.extends("next/core-web-vitals"),

  // ⛔ Ignore vendor files
  {
    ignores: [
      "src/assets/icons/fontawesome6/js/**",  // ignore all fontawesome JS
      "src/assets/icons/**",                  // (optional) ignore all icons
    ],
  },
];

export default eslintConfig;
