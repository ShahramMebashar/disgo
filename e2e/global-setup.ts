import { execFileSync } from 'node:child_process';

// Fail early with a clear message when the Go toolchain used by the per-test reset is missing.
export default async function globalSetup(): Promise<void> {
  try {
    execFileSync('go', ['version'], { stdio: 'ignore' });
  } catch {
    throw new Error('go toolchain not found on PATH (needed for cmd/fixture reset)');
  }
}
