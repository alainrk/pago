/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_URL?: string;
  // "1" shows the dev-only "Dev sign-in" button on the login page (make
  // run-dev-frontend). Never set it for a real build.
  readonly VITE_DEV_LOGIN?: string;
}

// Set by vite.config.ts at build time, see src/lib/version.ts.
declare const __BUILD_ID__: string;
