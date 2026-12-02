import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, renameSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, delimiter, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const root = fileURLToPath(new URL('../', import.meta.url));
const compiler = resolve(process.env.GOPURS_COMPILER_ROOT || join(root, '../..'));
const libraries = resolve(process.env.GOPURS_LIBRARY_ROOT || join(compiler, '..'));
const { findTypedCompiler } = await import(pathToFileURL(join(compiler, 'tools/build/native-workspace.mjs')));
const profile = process.argv.includes('--dev') ? 'dev' : 'release';
const race = process.argv.includes('--race');
const workspace = mkdtempSync(join(tmpdir(), 'gopurs-hello-world-build-'));
const destination = join(root, '.build');
mkdirSync(join(workspace, 'bin'));
mkdirSync(join(destination, 'logs'), { recursive: true });
symlinkSync(findTypedCompiler(compiler, process.env.GOPURS_PURS), join(workspace, 'bin/purs'));
cpSync(join(root, 'src'), join(workspace, 'src'), { recursive: true });

const dependencies = ['prelude', 'effect', 'console'];
const overrides = ['prelude', 'effect', 'console'];
const snapshots = join(workspace, '.spago', 'ports');
const excluded = new Set(['.git', '.spago', '.cache', '.build', 'node_modules', 'output', 'output.bak']);
mkdirSync(snapshots, { recursive: true });
for (const name of overrides) cpSync(join(libraries, 'gopurs-' + name), join(snapshots, 'gopurs-' + name), {
  recursive: true, verbatimSymlinks: true, filter: path => !excluded.has(basename(path)),
});
writeFileSync(join(workspace, 'spago.yaml'),
  'package:\n  name: hello-world\n  dependencies:\n' + dependencies.map(name => `    - ${name}\n`).join('') +
  'workspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n' +
  overrides.map(name => `    ${name}:\n      path: ${JSON.stringify(join(snapshots, 'gopurs-' + name))}\n`).join(''));

const env = { ...process.env, PATH: [join(workspace, 'bin'), process.env.PATH].join(delimiter),
  GOPURS_JS: process.env.GOPURS_JS || '1', GOPURS_RUST: '0', GOPURS_DAEMON: '0', GOPURS_RESIDENT: '0',
  GOPURS_GO_PACKAGES: process.env.GOPURS_GO_PACKAGES || '0',
  GOWORK: 'off', GOPURS_PBO_JOBS: '2', GOPURS_PREPARE_JOBS: '2' };
function run(label, command, args, cwd = workspace) {
  console.log(label);
  const result = spawnSync(command, args, { cwd, env, encoding: 'utf8', timeout: 180000, maxBuffer: 16 * 1024 * 1024 });
  const log = (result.stdout || '') + (result.stderr || '');
  writeFileSync(join(destination, 'logs', label + '.log'), log);
  assert.ifError(result.error);
  assert.equal(result.status, 0, `${label} failed in ${workspace}\n${log}`);
}

function stageGoOutput() {
  const source = join(workspace, 'output');
  const staged = join(destination, 'output');
  rmSync(staged, { recursive: true, force: true });
  mkdirSync(join(staged, 'main'), { recursive: true });
  for (const name of ['go.mod', 'go.sum', 'main/main.go']) {
    if (existsSync(join(source, name))) cpSync(join(source, name), join(staged, name));
  }
  cpSync(join(source, 'purescript'), join(staged, 'purescript'), {
    recursive: true,
    filter: path => statSync(path).isDirectory() || path.endsWith('.go'),
  });
  cpSync(join(source, 'gopurs_runtime'), join(staged, 'gopurs_runtime'), {
    recursive: true,
    filter: path => statSync(path).isDirectory() || path.endsWith('.go') || path.endsWith('.s'),
  });
  for (const name of readdirSync(staged, { recursive: true }).filter(name => name.endsWith('.go'))) {
    const path = join(staged, name);
    const content = readFileSync(path, 'utf8');
    const stable = content.replace(/^\/\/gopurs:missing-ffi-v1:(.+)$/gm, (_, json) => {
      const diagnostic = JSON.parse(json);
      for (const prefix of [snapshots + '/', workspace + '/']) {
        const start = diagnostic.path.indexOf(prefix);
        if (start !== -1) diagnostic.path = diagnostic.path.slice(start + prefix.length);
      }
      return '//gopurs:missing-ffi-v1:' + JSON.stringify(diagnostic);
    });
    if (stable !== content) writeFileSync(path, stable);
  }
  run('format', 'gofmt', ['-w', staged]);
  return staged;
}

console.log(`Workspace: ${workspace}`);
run('frontend', 'spago', ['build', ...(process.env.GOPURS_OFFLINE === '1' ? ['--offline'] : [])]);
run('generate', join(compiler, 'bin/gopurs'), ['--' + profile, '--main', 'Main']);
const goOutput = profile === 'release' ? stageGoOutput() : join(workspace, 'output');
run('build', 'go', ['build', '-mod=readonly', ...(race ? ['-race'] : []),
  ...(profile === 'dev' ? ['-gcflags=all=-N -l'] : []), '-o', join(destination, 'hello-world'), './main'], goOutput);
writeFileSync(join(destination, 'build.json'), JSON.stringify({ profile, race, compiler, libraries,
  host: env.GOPURS_JS === '1' ? 'javascript' : 'native',
  goModule: readFileSync(join(workspace, 'output/go.mod'), 'utf8') }, null, 2) + '\n');
if (profile === 'release') {
  const output = join(root, 'output');
  rmSync(output, { recursive: true, force: true });
  renameSync(goOutput, output);
  console.log(`Refreshed ${output}`);
}
if (process.env.GOPURS_TEST_KEEP_WORKSPACE !== '1') rmSync(workspace, { recursive: true, force: true });
console.log(`Built ${join(destination, 'hello-world')}`);
