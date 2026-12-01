import js from "@eslint/js";
import globals from "globals";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";
import { defineConfig } from "eslint/config";

export default defineConfig(
  // wailsjs/ lo genera Wails (bindings y runtime): no se edita ni se revisa.
  { ignores: ["dist", "node_modules", "wailsjs/**"] },
  {
    files: ["**/*.{ts,tsx,js}"],
    extends: [js.configs.recommended, ...tseslint.configs.recommended, reactHooks.configs.flat.recommended],
    languageOptions: { ecmaVersion: 2022, globals: { ...globals.browser, ...globals.node } },
    rules: {
      // Reglas del contrato: el texto de Line se pinta como texto, nunca como HTML.
      "no-restricted-syntax": [
        "error",
        { selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']", message: "Prohibido: el texto se pinta como texto." },
        { selector: "MemberExpression[property.name=/^(innerHTML|outerHTML)$/]", message: "Prohibido: el texto se pinta como texto." },
      ],
      "no-restricted-globals": ["error", { name: "localStorage", message: "Nada se guarda en localStorage." }, { name: "sessionStorage", message: "Nada se guarda en sessionStorage." }],
      "@typescript-eslint/no-unused-vars": ["error", { argsIgnorePattern: "^_" }],
    },
  },
  {
    files: ["src/**/*.{ts,tsx}"],
    ignores: ["src/**/*.test.{ts,tsx}", "src/test/**"],
    rules: {
      "max-lines": ["error", { max: 200, skipBlankLines: false, skipComments: false }],
      "max-lines-per-function": ["error", { max: 50, skipBlankLines: true, skipComments: true }],
    },
  },
  {
    // Única excepción: preferencias de la interfaz (p. ej., la vista de Gestión → Cuentas), con valores de una
    // lista cerrada. Nunca secretos ni datos de cuentas.
    files: ["src/hooks/useStoredChoice.ts"],
    rules: { "no-restricted-globals": ["error", { name: "sessionStorage", message: "Nada se guarda en sessionStorage." }] },
  },
  {
    files: ["src/**/*.test.{ts,tsx}", "src/test/**"],
    rules: {
      "no-restricted-globals": "off",
      // Los tests pueden LEER innerHTML para comprobar que nada se pinta como HTML.
      "no-restricted-syntax": ["error", { selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']", message: "Prohibido." }],
    },
  },
);
