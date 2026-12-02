import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const binary = fileURLToPath(new URL('../.build/hello-ffi', import.meta.url));

test('compiled hello-ffi binary calls Go FFI and prints greeting and 2 + 2 = 4', () => {
  const result = spawnSync(binary, [], { encoding: 'utf8', timeout: 10000 });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout, 'Hello from gopurs\n2 + 2 = 4\n');
  assert.doesNotMatch(result.stderr, /DATA RACE|panic:/);
});
