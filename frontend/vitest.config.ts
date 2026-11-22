import { coverageConfigDefaults, defineConfig, mergeConfig } from 'vitest/config';
import viteConfig from './vite.config';

export default mergeConfig(
  viteConfig,
  defineConfig({
    test: {
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      include: ['src/**/*.test.{ts,tsx}'],
      unstubEnvs: true,
      unstubGlobals: true,
      restoreMocks: true,
      coverage: {
        provider: 'v8',
        reporter: ['text'],
        include: ['src/**/*.{ts,tsx}'],
        exclude: [
          ...coverageConfigDefaults.exclude,
          'src/main.tsx',
          'src/test/**',
          'src/**/*.d.ts',
          'src/**/*.test.{ts,tsx}',
        ],
        thresholds: { lines: 80, statements: 80, branches: 70 },
      },
    },
  }),
);
