import js from '@eslint/js';
import tseslint from 'typescript-eslint';
import reactHooks from 'eslint-plugin-react-hooks';
import prettier from 'eslint-config-prettier';
import globals from 'globals';

export default tseslint.config(
  { ignores: ['dist', 'node_modules', 'src/api/schema.d.ts', 'playwright-report', 'test-results'] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    files: ['**/*.{ts,tsx}'],
    languageOptions: { globals: globals.browser },
    plugins: { 'react-hooks': reactHooks },
    rules: { ...reactHooks.configs.recommended.rules },
  },
  // Uso del sistema de diseño en las pantallas (R-11, FR-007). En «error» desde que US5 migró las
  // pantallas de 001 (T070–T079): `verificar:diseno` y el CI fallan.
  {
    files: ['src/features/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-syntax': [
        'error',
        {
          selector: 'JSXOpeningElement[name.name=/^(button|input|select|table|dialog|textarea)$/]',
          message: 'Use el componente de src/diseno (Boton, Campo, Lista, Tabla, Dialogo…), no la etiqueta nativa.',
        },
        {
          selector:
            "JSXAttribute[name.name='style'] Property[key.name=/^(color|background|backgroundColor|border|borderColor|fontSize|fontWeight|lineHeight|margin|marginTop|marginBottom|marginLeft|marginRight|padding|paddingTop|paddingBottom|paddingLeft|paddingRight|gap|width|height|borderRadius|boxShadow)$/]",
          message: 'Sin estilos en línea con colores o tamaños: use los componentes y clases de src/diseno.',
        },
      ],
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              regex: 'diseno/.+\\.module\\.css$',
              message: 'El CSS de un componente es privado: importe el componente desde src/diseno.',
            },
          ],
        },
      ],
    },
  },
  // Guiones de construcción y verificación (Node).
  { files: ['scripts/**/*.mjs'], languageOptions: { globals: globals.node } },
  // Guion previo al pintado: navegador, sin módulos.
  { files: ['public/**/*.js'], languageOptions: { globals: globals.browser, sourceType: 'script' } },
  prettier,
);
