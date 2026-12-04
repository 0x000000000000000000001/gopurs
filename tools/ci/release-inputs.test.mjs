import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, realpathSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { extractArtifact, fileSha256, flattenPages, githubContext, selectLatestJobs, selectQualifiedInputs, selectFixtureInputs, selectPreviewInputs, validateReportProducers, validateEnvironmentIdentity, validateFinalizationContext, verifyArtifactFile, selectRecoveryInputs, recoveryRequired } from './release-inputs.mjs';
import { recoveryBase, recoveryHash, recoveryTag } from './release-recovery.mjs';
import { qualityInventory } from '../release/release-quality-report.mjs';
import { fixtureBatches } from '../release/release-quality-resources.mjs';
import { fileURLToPath } from 'node:url';

const postRc20Fixtures = new Set([
  'tests/passing/CompositeRepresentationFlow.purs',
  'tests/passing/NativeArraySnoc.purs',
  'tests/passing/NativeCallbackRecords.purs',
  'tests/passing/PrivateSTRegions.purs',
  'tests/passing/SharedListNative.purs',
  'tests/passing/SharedListPayloads.purs',
  'tests/passing/SharedNestedRecords.purs',
  'tests/passing/SharedNestedRecordsMixed.purs',
  'tests/passing/SharedNestedRecordsNative.purs',
  'tests/passing/StringCodeUnitsLengthEquality.purs',
]);

function rc20Inventory() {
  const inventory = qualityInventory(fileURLToPath(new URL('../../', import.meta.url)));
  const targets = inventory.targets.filter(path => !postRc20Fixtures.has(path));
  return {
    ...inventory,
    targets,
    batches: fixtureBatches(targets).map((batch, batchIndex) => ({
      ...batch,
      batchIndex,
      name: `${batch.profile} fixtures ${batch.start + 1}-${batch.start + batch.targets.length}`,
    })),
  };
}

function recoveryFixture() {
  const convert = (data, context) => {
    data.context = context;
    Object.assign(data.run, { id: Number(context.runId), run_attempt: Number(context.runAttempt), head_sha: context.commit,
      head_branch: context.tag, repository: { full_name: context.repository }, head_repository: { full_name: context.repository } });
    data.tag.ref.ref = 'refs/tags/' + context.tag;
    data.tag.ref.object.sha = context.tag === recoveryBase.tag ? recoveryBase.tagObject : 'c'.repeat(40);
    Object.assign(data.tag.object, { sha: data.tag.ref.object.sha, tag: context.tag, object: { type: 'commit', sha: context.commit } });
    for (const job of data.jobs) Object.assign(job, { run_id: Number(context.runId), head_sha: context.commit });
    for (const artifact of data.artifacts) artifact.workflow_run = { id: Number(context.runId), head_sha: context.commit };
    return data;
  };
  const base = convert(fixture(), { ...recoveryBase, runAttempt: '2', target: 'linux-amd64' });
  base.run.status = 'completed';
  for (const target of ['linux-amd64', 'linux-arm64', 'darwin-arm64']) {
    const artifact = base.artifacts.find(row => row.name === `candidate-${target}-attempt-1`);
    if (artifact) base.artifacts.push({ ...artifact, id: artifact.id + 50000, name: `quality-${target}-attempt-1` });
  }
  const current = convert(fixture(), { repository: recoveryBase.repository, commit: 'd'.repeat(40), tag: recoveryTag, runId: '999', runAttempt: '2', target: 'linux-amd64' });
  current.jobs = current.jobs.filter(job => job.name.endsWith('shard 0)')).map(job => ({ ...job, id: job.id + 10000 }));
  current.artifacts = current.artifacts.filter(artifact => artifact.name.startsWith('fixtures-linux-amd64-0-')).map(artifact => ({ ...artifact, id: artifact.id + 10000 }));
  current.jobs.push({ ...current.jobs[0], id: 20000, name: 'repackage and smoke (linux-amd64)' });
  current.artifacts.push({ ...current.artifacts[0], id: 20001, name: 'repackaged-linux-amd64-attempt-1' });
  const manifest = { schema: 1, enabled: true, base: recoveryBase, targetTag: recoveryTag, fixtureSources: [], goldens: [{ path: 'tests/passing-snapshots/1110.go', fixture: 'tests/passing/1110.purs', beforeSha256: 'a'.repeat(64), afterSha256: 'b'.repeat(64) }] };
  return { base, current, manifest, proof: { manifestSha256: recoveryHash(JSON.stringify(manifest)), changes: [] }, inventory: rc20Inventory() };
}

test('one-hop RC20 recovery keeps real producer origins and selects only changed or missing shards', () => {
  const data = recoveryFixture();
  assert.deepEqual(recoveryRequired(data.base, data.inventory, data.manifest).map(row => [row.target, row.shard]), [
    ['linux-amd64', 0], ['linux-arm64', 0], ['darwin-arm64', 0],
  ]);
  const selected = selectRecoveryInputs(data);
  assert.equal(selected.schema, 3);
  assert.deepEqual(selected.artifacts.map(row => row.runId), [recoveryBase.runId, '999', recoveryBase.runId, recoveryBase.runId, recoveryBase.runId]);
  assert.equal(selected.artifacts[1].producerJobId, 10002);
  const core = { ...identity({ ...selected, source: { commit: recoveryBase.commit }, github: { ...selected.github, runId: recoveryBase.runId } }) };
  selected.qualificationIdentity = core;
  assert.equal(validateFinalizationContext(selected, core, environment(data.current.context)), selected);
  const prepared = selectRecoveryInputs(data, { fixtures: true });
  assert.deepEqual(prepared.artifacts.map(row => row.runId), [recoveryBase.runId, recoveryBase.runId]);
  data.base.jobs.find(job => job.name === 'fixtures (linux-amd64, shard 3)').conclusion = 'failure';
  assert.ok(recoveryRequired(data.base, data.inventory, data.manifest).some(row => row.target === 'linux-amd64' && row.shard === 3));
  assert.throws(() => selectRecoveryInputs(data), /Missing producer/);
});

test('RC20 recovery rejects substituted runs, artifacts, extra jobs and visible newer failures', () => {
  for (const mutate of [
    data => { data.base.run.status = 'in_progress'; },
    data => { data.base.context.commit = 'f'.repeat(40); },
    data => { data.base.tag.object.verification.verified = false; },
    data => { data.base.jobs[0].conclusion = 'failure'; },
    data => { data.current.jobs[0].conclusion = 'failure'; },
    data => { data.current.jobs.push({ ...data.current.jobs[0], id: 99999, run_attempt: 2, conclusion: 'failure' }); },
    data => { data.current.jobs.push({ ...data.current.jobs[0], id: 88888, name: 'build and test (linux-amd64)' }); },
    data => { data.current.jobs.push({ ...data.current.jobs[0], id: 88888, name: 'fixtures (linux-amd64, shard 3)' }); },
    data => { data.current.artifacts[0].workflow_run.id = Number(recoveryBase.runId); },
    data => { data.current.artifacts[0].digest = 'bad'; },
    data => { data.current.context.tag = 'v0.1.0'; },
    data => { data.current.jobs.at(-1).conclusion = 'failure'; },
    data => { data.current.artifacts.at(-1).workflow_run.head_sha = recoveryBase.commit; },
  ]) {
    const data = recoveryFixture(); mutate(data);
    assert.throws(() => selectRecoveryInputs(data), mutate.toString());
  }
});

test('RC20 recovery never inherits successful shards invalidated by either fixture FFI migration', () => {
  const data = recoveryFixture();
  data.manifest.fixtureSources = ['PolyLabels', 'RowUnion'].map(name => ({
    path: `tests/passing/${name}.go`, fixture: `tests/passing/${name}.purs`, beforeSha256: 'a'.repeat(64), afterSha256: 'b'.repeat(64),
  }));
  data.proof.manifestSha256 = recoveryHash(JSON.stringify(data.manifest));
  assert.deepEqual(recoveryRequired(data.base, data.inventory, data.manifest).map(row => [row.target, row.shard]), [
    ['linux-amd64', 0], ['linux-amd64', 1], ['linux-amd64', 2],
    ['linux-arm64', 0], ['linux-arm64', 1], ['linux-arm64', 2],
    ['darwin-arm64', 0], ['darwin-arm64', 1], ['darwin-arm64', 2],
  ]);
  // All base shards passed, but the current run has only rerun shard 0.
  assert.throws(() => selectRecoveryInputs(data), /Missing producer job/);
});

function fixture() {
  const context = { repository: 'owner/gopurs', commit: 'a'.repeat(40), tag: 'v0.1.0-rc.7', runId: '42', runAttempt: '2', target: 'linux-amd64' };
  const jobs = ['linux-amd64', 'linux-arm64', 'darwin-arm64'].flatMap(target => [
    'build and test (' + target + ')', ...[0, 1, 2, 3].map(shard => 'fixtures (' + target + ', shard ' + shard + ')'),
  ]).map((name, index) => ({ id: index + 1, name, run_id: 42, run_attempt: 1, head_sha: context.commit,
    status: 'completed', conclusion: 'success', started_at: '2026-10-30T00:00:00Z', completed_at: '2026-10-30T00:10:00Z' }));
  const artifacts = ['candidate-linux-amd64', ...[0, 1, 2, 3].map(shard => 'fixtures-linux-amd64-' + shard)].map((name, index) => ({
    id: 100 + index, name: name + '-attempt-1', size_in_bytes: 128, digest: 'sha256:' + 'b'.repeat(64), expired: false,
    created_at: '2026-10-30T00:05:00Z', updated_at: '2026-10-31T00:00:00Z', workflow_run: { id: 42, head_sha: context.commit },
  }));
  artifacts.push({ ...artifacts[0], id: 9999, name: 'fixture-environment-linux-amd64-attempt-1' });
  const tag = { ref: { ref: 'refs/tags/' + context.tag, object: { type: 'tag', sha: 'c'.repeat(40) } },
    object: { sha: 'c'.repeat(40), tag: context.tag, object: { type: 'commit', sha: context.commit }, verification: { verified: true } } };
  const run = { id: 42, run_attempt: 2, head_sha: context.commit, head_branch: context.tag, event: 'push', path: '.github/workflows/ci.yml',
    status: 'in_progress', repository: { full_name: context.repository }, head_repository: { full_name: context.repository } };
  return { context, jobs, artifacts, tag, run };
}

function environment(context) {
  return { CI: 'true', GITHUB_ACTIONS: 'true', RUNNER_ENVIRONMENT: 'github-hosted', GITHUB_SERVER_URL: 'https://github.com',
    GITHUB_EVENT_NAME: 'push', GITHUB_REF_TYPE: 'tag', GITHUB_REPOSITORY: context.repository, GITHUB_SHA: context.commit,
    GITHUB_REF_NAME: context.tag, GITHUB_REF: 'refs/tags/' + context.tag, GITHUB_RUN_ID: context.runId, GITHUB_RUN_ATTEMPT: context.runAttempt,
    GOPURS_RELEASE_TARGET: context.target, GITHUB_WORKFLOW_SHA: context.commit,
    GITHUB_WORKFLOW_REF: context.repository + '/.github/workflows/ci.yml@refs/tags/' + context.tag };
}

function identity(selected) {
  return { source: { commit: selected.source.commit, dirty: false }, target: selected.target,
    compiler: { javascriptSha256: 'd'.repeat(64), nativeSha256: 'e'.repeat(64) },
    environment: { profile: '/nix/store/' + 'a'.repeat(32) + '-gopurs-env', profileSha256: 'b'.repeat(64), closureSha256: 'c'.repeat(64), shell: '/nix/store/' + 'd'.repeat(32) + '-bash/bin/bash' },
    github: { repository: selected.github.repository, runId: selected.github.runId, runAttempt: selected.jobs.find(job => job.name === 'build and test (' + selected.target + ')').attempt } };
}

test('finalization attempt two reuses the exact successful qualification from attempt one', () => {
  const data = fixture(), selected = selectQualifiedInputs(data), core = identity(selected);
  assert.ok(selected.jobs.every(job => job.attempt === '1'));
  assert.equal(selected.github.finalizationAttempt, '2');
  assert.equal(selected.jobs.length, 15); assert.equal(selected.artifacts.length, 5);
  assert.deepEqual(selected.artifacts.map(artifact => artifact.producerJobId), [1, 2, 3, 4, 5]);
  for (const status of ['queued', 'completed']) {
    assert.deepEqual(selectQualifiedInputs({ ...data, run: { ...data.run, status } }), selected);
  }
  selected.qualificationIdentity = structuredClone(core);
  assert.equal(validateFinalizationContext(selected, core, environment(data.context)), selected);
  assert.deepEqual(githubContext(environment(data.context)), data.context);
  // Updated metadata is harmless; only creation binds the immutable archive to its producer.
  assert.equal(selectQualifiedInputs(data).artifacts[0].id, 100);
});

test('copied successful jobs retain the original identity only with matching execution evidence', () => {
  const data = fixture(), original = { ...data.jobs[0], created_at: '2026-10-29T23:59:59Z',
    runner_id: 123, runner_name: 'GitHub Actions 123',
    steps: [{ name: 'Build', number: 1, status: 'completed', conclusion: 'success',
      started_at: data.jobs[0].started_at, completed_at: data.jobs[0].completed_at }] };
  const copy = { ...structuredClone(original), id: 1000, run_attempt: 2, created_at: '2026-10-30T01:00:00Z' };
  assert.deepEqual(selectLatestJobs([copy, original], data.context).get(original.name), original);
  for (const mutate of [
    job => { job.steps[0].name = 'Different execution'; },
    job => { job.runner_id++; }, job => { job.runner_name = 'different'; },
    job => { job.completed_at = '2026-10-30T00:11:00Z'; },
    job => { job.steps = []; }, job => { delete job.steps; },
  ]) {
    const changed = structuredClone(copy); mutate(changed);
    assert.throws(() => selectLatestJobs([original, changed], data.context), /copied job/i);
  }
  assert.throws(() => selectLatestJobs([copy], data.context), /copied job/i);
  const failed = { ...structuredClone(copy), status: 'completed', conclusion: 'failure',
    created_at: '2026-10-30T00:59:59Z', started_at: '2026-10-30T01:00:00Z', completed_at: '2026-10-30T01:10:00Z' };
  assert.equal(selectLatestJobs([original, failed], data.context).get(original.name).id, failed.id);
  const laterCopy = { ...copy, id: 2000, run_attempt: 3, created_at: '2026-10-30T02:00:00Z' };
  assert.throws(() => selectLatestJobs([original, failed, laterCopy], { ...data.context, runAttempt: '3' }), /copied job/i);
});

test('latest actual qualification jobs must all succeed without hiding newer failures', () => {
  const mutations = [
    data => data.jobs.push({ ...data.jobs[0], id: 1000, run_attempt: 2, conclusion: 'failure' }),
    data => data.jobs.push({ ...data.jobs[0], id: 1000, run_attempt: 2, status: 'in_progress', conclusion: null }),
    data => data.jobs.push({ ...data.jobs[0], id: 1000, run_attempt: 2, status: 'queued', conclusion: null }),
    data => { data.jobs[0].status = 'queued'; data.jobs[0].conclusion = null; },
    data => { data.jobs[0].conclusion = 'failure'; },
    data => data.jobs.push({ ...data.jobs[0], id: 1000, run_attempt: 2 }),
    data => data.jobs.push({ ...data.jobs[0], id: 1000 }),
    data => data.jobs.pop(),
    data => data.jobs.push({ ...data.jobs[0], id: 1000, name: 'fixtures (linux-amd64, shard 4)' }),
    data => { data.jobs[0].run_attempt = 3; },
    data => { data.jobs[0].run_id = 43; },
    data => { data.jobs[0].head_sha = 'f'.repeat(40); },
  ];
  for (const status of ['in_progress', 'queued']) {
    mutations.forEach((mutate, index) => {
      const data = fixture(); data.run.status = status; mutate(data);
      assert.throws(() => selectQualifiedInputs(data), undefined, 'job mutation ' + index + ' during ' + status);
    });
  }
  const newer = fixture();
  newer.jobs = [...newer.jobs.map(job => ({ ...job, conclusion: 'failure' })),
    ...newer.jobs.map(job => ({ ...job, id: job.id + 1000, run_attempt: 2, started_at: '2026-10-30T01:00:00Z', completed_at: '2026-10-30T01:10:00Z' }))];
  assert.throws(() => selectQualifiedInputs(newer), /Expected one artifact/);
  newer.artifacts.forEach(artifact => { artifact.name = artifact.name.replace('-attempt-1', '-attempt-2'); });
  assert.throws(() => selectQualifiedInputs(newer), /Artifact was not created/);
  newer.artifacts.forEach(artifact => { artifact.created_at = '2026-10-30T01:05:00Z'; });
  assert.ok(selectQualifiedInputs(newer).jobs.every(job => job.attempt === '2'));
});

test('a retry selects only the repaired shard from its real new attempt and retains original producers', () => {
  const data = fixture(), original = data.jobs[3];
  data.jobs.push({ ...original, id: 999, run_attempt: 2, started_at: '2026-10-30T01:00:00Z', completed_at: '2026-10-30T01:10:00Z' });
  data.artifacts.push({ ...data.artifacts[3], id: 999, name: 'fixtures-linux-amd64-2-attempt-2', created_at: '2026-10-30T01:05:00Z' });
  const selected = selectQualifiedInputs(data), core = identity(selected);
  assert.deepEqual(selected.artifacts.map(value => value.attempt), ['1', '1', '1', '2', '1']);
  assert.equal(selected.artifacts[3].producerJobId, 999);
  selected.qualificationIdentity = structuredClone(core);
  validateFinalizationContext(selected, core, environment(data.context));
  const reports = [0, 1, 2, 3].map(index => ({ phase: 'fixtures', shard: { index, count: 4 },
    identity: { ...core, github: { ...core.github, runAttempt: index === 2 ? '2' : '1' } } }));
  validateReportProducers(selected, { phase: 'core', identity: core }, reports);
  reports[2].identity.github.runAttempt = '1';
  assert.throws(() => validateReportProducers(selected, { phase: 'core', identity: core }, reports), /actual artifact producer/);
  data.jobs.at(-1).conclusion = 'failure';
  assert.throws(() => selectQualifiedInputs(data), /latest qualification job/);
});

test('fixture inputs select exact candidate and environment from the original build, never a copied rerun label', () => {
  const data = fixture();
  const selected = selectFixtureInputs(data);
  assert.deepEqual(selected.artifacts.map(value => value.logicalName), ['candidate-linux-amd64', 'fixture-environment-linux-amd64']);
  assert.deepEqual(selected.artifacts.map(value => value.attempt), ['1', '1']);
  assert.equal(selected.jobs.length, 1);
  // GitHub may report the aggregate run queued while this shard imports a completed build.
  data.run.status = 'queued';
  data.jobs = data.jobs.map((job, index) => index === 0 ? job : {
    ...job, status: 'queued', conclusion: null, started_at: null, completed_at: null,
  });
  assert.deepEqual(selectFixtureInputs(data), selected);
  for (const mutate of [
    changed => { changed.jobs[0].status = 'queued'; changed.jobs[0].conclusion = null; },
    changed => { changed.jobs[0].conclusion = 'failure'; },
    changed => changed.jobs.push({ ...changed.jobs[0], id: 1000, run_attempt: 2, status: 'queued', conclusion: null }),
    changed => changed.jobs.push({ ...changed.jobs[0], id: 1000, run_attempt: 2, conclusion: 'failure' }),
    changed => { changed.artifacts[0].workflow_run.id = 43; },
    changed => { changed.artifacts[0].workflow_run.head_sha = 'f'.repeat(40); },
    changed => { changed.artifacts[0].digest = 'sha256:bad'; },
    changed => { changed.artifacts.at(-1).expired = true; },
  ]) {
    const changed = structuredClone(data); mutate(changed);
    assert.throws(() => selectFixtureInputs(changed));
  }
  data.artifacts.find(a => a.name.startsWith('fixture-environment-')).name = 'fixture-environment-linux-amd64-attempt-2';
  assert.throws(() => selectFixtureInputs(data), /Expected one artifact/);
});

test('unsigned preview validates its branch workflow_dispatch identity without asserting tag qualification', () => {
  const data = fixture(); data.context.ref = 'refs/heads/edge'; delete data.context.tag;
  data.run.event = 'workflow_dispatch'; data.run.head_branch = 'edge'; delete data.tag;
  const selected = selectPreviewInputs(data);
  assert.deepEqual(selected.source, { commit: data.context.commit, ref: 'refs/heads/edge' });
  data.run.status = 'queued';
  assert.deepEqual(selectPreviewInputs(data), selected);
  assert.equal(selectFixtureInputs(data, true).jobs.length, 1);
  data.run.event = 'pull_request';
  assert.throws(() => selectPreviewInputs(data));
});

test('run, workflow, source and verified annotated tag identities cannot be substituted', () => {
  const mutations = [
    data => { data.run.head_sha = 'f'.repeat(40); }, data => { data.run.head_branch = 'main'; },
    data => { data.run.repository.full_name = 'other/gopurs'; }, data => { data.run.head_repository.full_name = 'other/gopurs'; },
    data => { data.run.event = 'workflow_dispatch'; }, data => { data.run.path = '.github/workflows/other.yml'; },
    data => { data.run.id = 43; }, data => { data.run.run_attempt = 1; },
    data => { data.tag.ref.object.type = 'commit'; }, data => { data.tag.object.verification.verified = false; },
    data => { data.tag.object.object.sha = 'f'.repeat(40); }, data => { data.tag.object.sha = 'f'.repeat(40); },
    data => { data.tag.object.tag = 'v0.1.0-rc.6'; }, data => { data.tag.ref.ref = 'refs/heads/main'; },
  ];
  for (const select of [selectQualifiedInputs, selectFixtureInputs]) {
    for (const status of ['in_progress', 'queued']) {
      mutations.forEach((mutate, index) => {
        const data = fixture(); data.run.status = status; mutate(data);
        assert.throws(() => select(data), undefined, 'source mutation ' + index + ' during ' + status);
      });
    }
    for (const status of ['requested', 'waiting', 'pending', 'unknown', undefined, null]) {
      const data = fixture(); data.run.status = status;
      assert.throws(() => select(data), undefined, 'unsupported run status ' + status);
    }
  }
});

test('artifact selection rejects omissions, ambiguity and wrong producer, run or digest', () => {
  const mutations = [
    data => data.artifacts.pop(), data => data.artifacts.splice(4, 1), data => data.artifacts.push({ ...data.artifacts[0], id: 999 }),
    data => { data.artifacts[4].name = 'fixtures-linux-amd64-4'; }, data => { data.artifacts[0].expired = true; },
    data => { data.artifacts[0].workflow_run.id = 43; }, data => { data.artifacts[0].workflow_run.head_sha = 'f'.repeat(40); },
    data => { data.artifacts[0].digest = 'sha256:short'; }, data => { data.artifacts[0].size_in_bytes = 0; },
    data => { data.artifacts[0].size_in_bytes = 1.5; }, data => { data.artifacts[0].id = -1; },
    data => { data.artifacts[1].id = data.artifacts[0].id; }, data => { delete data.artifacts[0].created_at; },
    data => { data.artifacts[0].created_at = '2026-10-29T23:59:59Z'; }, data => { data.artifacts[0].created_at = '2026-10-30T00:10:01Z'; },
  ];
  for (const status of ['in_progress', 'queued']) {
    mutations.forEach((mutate, index) => {
      const data = fixture(); data.run.status = status; mutate(data);
      assert.throws(() => selectQualifiedInputs(data), undefined, 'artifact mutation ' + index + ' during ' + status);
    });
  }
});

test('merged reports retain qualification identity while finalization remains bound to the current attempt', () => {
  const mutations = [
    (selected, core) => { core.environment = {}; selected.qualificationIdentity.environment = {}; },
    (selected, core) => { core.environment.profileSha256 = 'bad'; selected.qualificationIdentity.environment.profileSha256 = 'bad'; },
    (selected, core) => { core.compiler.nativeSha256 = 'f'.repeat(64); },
    (selected, core) => { core.compiler.javascriptSha256 = 'f'.repeat(64); },
    (selected, core) => { core.source.dirty = true; }, (selected, core) => { core.source.commit = 'f'.repeat(40); },
    (selected, core) => { core.target = 'darwin-arm64'; }, (selected, core) => { core.github.runAttempt = '2'; },
    selected => { selected.github.finalizationAttempt = '1'; }, selected => { selected.jobs[0].attempt = '2'; },
    selected => { selected.environmentArtifact.attempt = '2'; }, selected => { selected.environmentArtifact.producerJobId = 2; },
    selected => { selected.artifacts[0].producerJobId = 2; }, selected => { selected.source.tag = 'v0.1.0-rc.6'; },
    (selected, core, env) => { env.GITHUB_WORKFLOW_SHA = 'f'.repeat(40); },
    (selected, core, env) => { env.GITHUB_REF = 'refs/heads/main'; },
    (selected, core, env) => { env.GITHUB_REPOSITORY = 'other/gopurs'; },
    (selected, core, env) => { env.GITHUB_RUN_ID = '43'; },
  ];
  mutations.forEach((mutate, index) => {
    const data = fixture(), selected = selectQualifiedInputs(data), core = identity(selected), env = environment(data.context);
    selected.qualificationIdentity = structuredClone(core); mutate(selected, core, env);
    assert.throws(() => validateFinalizationContext(selected, core, env), undefined, 'context mutation ' + index);
  });
});

test('paginated API responses must be complete and internally consistent', () => {
  assert.deepEqual(flattenPages([{ total_count: 2, jobs: [1] }, { total_count: 2, jobs: [2] }], 'jobs'), [1, 2]);
  assert.throws(() => flattenPages([{ total_count: 2, jobs: [1] }], 'jobs'));
  assert.throws(() => flattenPages([{ total_count: 2, jobs: [1] }, { total_count: 3, jobs: [2] }], 'jobs'));
});

const zipPython = String.raw`
import json, struct, sys, warnings, zipfile
path, entries, encrypted = sys.argv[1], json.loads(sys.argv[2]), sys.argv[3] == 'true'
with warnings.catch_warnings():
    warnings.simplefilter('ignore', UserWarning)
    with zipfile.ZipFile(path, 'w') as output:
        for entry in entries:
            info = zipfile.ZipInfo(entry['name'])
            info.create_system = 3
            info.external_attr = entry.get('mode', 0o100644) << 16
            output.writestr(info, entry.get('data', 'ok'))
if encrypted:
    data = bytearray(open(path, 'rb').read())
    for marker, offset in [(b'PK\x03\x04', 6), (b'PK\x01\x02', 8)]:
        index = data.index(marker) + offset
        struct.pack_into('<H', data, index, struct.unpack_from('<H', data, index)[0] | 1)
    open(path, 'wb').write(data)
`;
function archive(root, entries, encrypted = false) {
  const path = join(root, 'archive.zip');
  execFileSync('python3', ['-c', zipPython, path, JSON.stringify(entries), String(encrypted)]);
  return { path, artifact: { id: 123, size: statSync(path).size, digest: 'sha256:' + fileSha256(path) } };
}

test('recovery prepare-fixtures CLI completes its real ESM graph and writes verified inputs', t => {
  const root = realpathSync(mkdtempSync(join(tmpdir(), 'gopurs-recovery-cli-')));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const data = recoveryFixture(), context = data.current.context;
  const before = 'old golden', after = 'reviewed golden';
  Object.assign(data.manifest.goldens[0], { beforeSha256: recoveryHash(before), afterSha256: recoveryHash(after) });
  data.proof.manifestSha256 = recoveryHash(JSON.stringify(data.manifest));
  const selected = selectRecoveryInputs(data, { fixtures: true });
  const core = { identity: identity({ ...selected, source: { commit: recoveryBase.commit }, github: { ...selected.github, runId: recoveryBase.runId } }) };
  const downloads = {};
  for (const [id, entries] of [[100, [{ name: 'gopurs-0.1.0-rc.20-linux-amd64-quality.json', data: JSON.stringify(core) }]],
    [9999, [{ name: 'prepared-environment.txt', data: 'retained closure' }]]]) {
    const zip = archive(root, entries), artifact = data.base.artifacts.find(row => row.id === id);
    Object.assign(artifact, { size_in_bytes: zip.artifact.size, digest: zip.artifact.digest });
    downloads[`repos/${context.repository}/actions/artifacts/${id}/zip`] = readFileSync(zip.path).toString('base64');
  }
  const api = {};
  for (const value of [data.base, data.current]) {
    const prefix = `repos/${context.repository}/`, run = `${prefix}actions/runs/${value.context.runId}`;
    Object.assign(api, { [run]: value.run,
      [`${run}/jobs?filter=all&per_page=100`]: [{ total_count: value.jobs.length, jobs: value.jobs }],
      [`${run}/artifacts?per_page=100`]: [{ total_count: value.artifacts.length, artifacts: value.artifacts }],
      [`${prefix}git/ref/tags/${value.context.tag}`]: value.tag.ref,
      [`${prefix}git/tags/${value.tag.object.sha}`]: value.tag.object });
  }
  const git = {}, answer = (args, value) => { git[JSON.stringify(args)] = value; };
  answer(['rev-parse', 'HEAD'], context.commit);
  answer(['status', '--porcelain', '--untracked-files=all'], '');
  answer(['cat-file', '-t', `refs/tags/${context.tag}`], 'tag');
  answer(['rev-parse', `refs/tags/${context.tag}^{commit}`], context.commit);
  answer(['rev-parse', `refs/tags/${context.tag}`], data.current.tag.object.sha);
  answer(['rev-parse', `${recoveryBase.tag}^{commit}`], recoveryBase.commit);
  answer(['rev-parse', recoveryBase.tag], recoveryBase.tagObject);
  const changes = [{ path: data.manifest.goldens[0].path, before, after },
    { path: 'package.json', before: JSON.stringify({ version: '0.1.0-rc.20' }), after: JSON.stringify({ version: recoveryTag.slice(1) }) },
    { path: 'package-lock.json', before: JSON.stringify({ version: '0.1.0-rc.20', packages: { '': { version: '0.1.0-rc.20' } } }),
      after: JSON.stringify({ version: recoveryTag.slice(1), packages: { '': { version: recoveryTag.slice(1) } } }) }];
  answer(['diff', '--raw', '-z', '--no-renames', '--no-abbrev', recoveryBase.commit, 'HEAD'],
    changes.map(({ path }) => `:100644 100644 ${'a'.repeat(40)} ${'b'.repeat(40)} M\0${path}\0`).join(''));
  for (const value of changes) {
    answer(['show', `${recoveryBase.commit}:${value.path}`], value.before);
    answer(['show', `HEAD:${value.path}`], value.after);
  }
  const config = join(root, 'io.json'), preload = join(root, 'io.mjs'), trace = join(root, 'io.log');
  const excludedPassing = [...postRc20Fixtures].map(path => path.slice('tests/passing/'.length));
  writeFileSync(config, JSON.stringify({ git, api, downloads, manifest: data.manifest, trace, excludedPassing }));
  // Stub only external Git/GitHub I/O and filter post-RC20 fixtures so the historical RC20 CLI test sees RC20's 401 fixtures.
  writeFileSync(preload, `import child from 'node:child_process'; import fs from 'node:fs'; import { syncBuiltinESMExports } from 'node:module';
const data=JSON.parse(fs.readFileSync(process.env.GOPURS_CLI_IO,'utf8')), read=fs.readFileSync, readdir=fs.readdirSync, exec=child.execFileSync;
const excluded=new Set(data.excludedPassing);
fs.readFileSync=function(path,options) { if (String(path).endsWith('/tools/ci/rc20-recovery.json')) {
  const text=JSON.stringify(data.manifest); return options==='utf8' ? text : Buffer.from(text); } return read(path,options); };
fs.readdirSync=function(path,options) { const entries=readdir(path,options);
  if (String(path).endsWith('/tests/passing')) return entries.filter(name => !excluded.has(typeof name==='string' ? name : name.name));
  return entries; };
child.execFileSync=function(command,args,options={}) {
  fs.appendFileSync(data.trace,JSON.stringify({command,args:command==='python3' ? ['ZIP extraction'] : args})+'\\n');
  if(command==='python3') return exec(command,args,options);
  let value;
  if(command==='git') value=data.git[JSON.stringify(args)];
  else if(command==='gh') { const endpoint=args.at(-1);
    if(Object.hasOwn(data.downloads,endpoint)) { fs.writeFileSync(options.stdio[1],Buffer.from(data.downloads[endpoint],'base64')); return Buffer.alloc(0); }
    if(Object.hasOwn(data.api,endpoint)) value=JSON.stringify(data.api[endpoint]); }
  if(value===undefined) throw new Error('Unexpected external I/O: '+command+' '+JSON.stringify(args));
  return options.encoding ? value : Buffer.from(value);
}; syncBuiltinESMExports();`);
  const output = join(root, 'inputs.json');
  const result = spawnSync(process.execPath, ['--import', preload, fileURLToPath(new URL('./release-inputs.mjs', import.meta.url)),
    'prepare-fixtures', '--release', join(root, 'candidate'), '--environment', join(root, 'environment'), '--out', output],
  { encoding: 'utf8', timeout: 10000, env: { ...process.env, ...environment(context), RUNNER_TEMP: root, GOPURS_CLI_IO: config } });
  assert.equal(result.status, 0, `${result.error ?? ''}\n${result.stderr}`);
  assert.doesNotMatch(result.stderr, /unsettled top-level await/);
  const actual = JSON.parse(readFileSync(output, 'utf8'));
  assert.equal(actual.schema, 3);
  assert.deepEqual(actual.source, selected.source);
  assert.deepEqual(actual.qualificationIdentity, core.identity);
  assert.deepEqual(actual.recovery.required, selected.recovery.required);
  assert.deepEqual(actual.artifacts.map(row => row.id), [100, 9999]);
  assert.equal(readFileSync(join(root, 'environment/prepared-environment.txt'), 'utf8'), 'retained closure');
  assert.equal(readFileSync(trace, 'utf8').split('\n').filter(line => line.includes('ZIP extraction')).length, 2);
});

test('ZIP bytes are verified before extraction into a fresh destination', t => {
  const root = mkdtempSync(join(tmpdir(), 'gopurs-release-inputs-'));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const { path, artifact } = archive(root, [{ name: 'logs/quality.json', data: '{}' }]), destination = join(root, 'unpacked');
  assert.throws(() => verifyArtifactFile({ ...artifact, digest: 'sha256:' + '0'.repeat(64) }, path));
  assert.throws(() => extractArtifact({ ...artifact, size: artifact.size + 1 }, path, destination));
  assert.equal(existsSync(destination), false);
  assert.equal(extractArtifact(artifact, path, destination), 2);
  assert.equal(readFileSync(join(destination, 'logs/quality.json'), 'utf8'), '{}');
  assert.throws(() => extractArtifact(artifact, path, destination));
  const link = join(root, 'linked'); symlinkSync(destination, link);
  assert.throws(() => extractArtifact(artifact, path, link));
});

test('hostile ZIP members, encryption and expansion over budget are rejected before creating files', t => {
  const root = mkdtempSync(join(tmpdir(), 'gopurs-release-inputs-hostile-'));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const cases = [
    [{ name: '/absolute' }], [{ name: '../escape' }], [{ name: 'nested/../escape' }], [{ name: 'a\\escape' }], [{ name: 'C:/escape' }],
    [{ name: 'a' }, { name: 'a' }], [{ name: 'a' }, { name: 'A' }], [{ name: 'a', mode: 0o120777 }], [{ name: 'a', mode: 0o020644 }],
    [{ name: 'a' }, { name: 'a/file' }], [{ name: 'a//' }],
  ];
  cases.forEach((entries, index) => {
    const { path, artifact } = archive(root, entries), destination = join(root, 'case-' + index);
    assert.throws(() => extractArtifact(artifact, path, destination), undefined, 'ZIP mutation ' + index);
    assert.equal(existsSync(destination), false);
  });
  const encrypted = archive(root, [{ name: 'encrypted' }], true);
  assert.throws(() => extractArtifact(encrypted.artifact, encrypted.path, join(root, 'encrypted')));
  const oversized = archive(root, [{ name: 'large', data: 'ab' }]);
  assert.throws(() => extractArtifact(oversized.artifact, oversized.path, join(root, 'oversized'), 1));
  assert.equal(existsSync(join(root, 'oversized')), false);
});


test('qualification environments require the exact retained Nix bash as well as profile and closure', () => {
  const value = identity(selectQualifiedInputs(fixture())).environment;
  validateEnvironmentIdentity(value);
  for (const shell of [undefined, '/bin/bash', '/nix/store/' + 'd'.repeat(32) + '-bash/bin/sh',
    '/nix/store/' + 'd'.repeat(32) + '-bash/bin/../bin/bash',
    '/nix/store/' + 'e'.repeat(32) + '-bash/bin/bash']) {
    const changed = { ...value, shell };
    if (shell === undefined) delete changed.shell;
    assert.throws(() => validateEnvironmentIdentity(changed), undefined, String(shell));
  }
});
