// Staged-file checks shared by the frontend and backend.
// Paths are relative to the git root because hooks run there.
const prettier = 'frontend/node_modules/.bin/prettier';
const eslint = 'frontend/node_modules/.bin/eslint';
const eslintConfig = 'frontend/eslint.config.js';

export default {
  'frontend/**/*.{ts,tsx}': [
    `${prettier} --write`,
    `${eslint} --fix --max-warnings 0 --no-warn-ignored --config ${eslintConfig}`,
  ],
  'frontend/**/*.{js,cjs,mjs,json,md,css}': `${prettier} --write`,
  'backend/**/*.go': 'gofmt -w',
};
