import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {mkdirSync,readFileSync,readdirSync,rmSync,symlinkSync,writeFileSync} from 'node:fs';
import {delimiter,join} from 'node:path';
import {fileURLToPath} from 'node:url';
import test from 'node:test';
import {corePackages,createWorkspace,prepareFixture} from '../harness/test-workspace.mjs';
import {findTypedCompiler} from '../build/native-workspace.mjs';
const root=fileURLToPath(new URL('../../',import.meta.url));
const modes=[{name:'js',GOPURS_JS:'1'},{name:'native-parallel',GOPURS_JS:'0'}].filter(x=>!process.env.GOPURS_TEST_MODES||process.env.GOPURS_TEST_MODES.split(',').includes(x.name));
const euclidean=(a,b)=>b===0?0:((a%Math.abs(b))+Math.abs(b))%Math.abs(b);
const product=(a,b)=>(a*b)|0;
function weighted(values){let result=0;for(let i=0;i<values.length;i++)result=(result+product(1+i%2,values[i]))|0;return result;}
const minimum=-2147483648,maximum=2147483647,unsignedJs=4294967295,unsignedGo=-1,quotient=2147483648;
function buildExpected(unsigned){
 const cases=[ [[],[]],[[1],[]],[[1,2,3,4,5],[-1,0,2]],[[-7,0,-7,4,-2],[1,1]],[[minimum,maximum,unsigned,quotient,0,-1],[unsigned,minimum]],[Array.from({length:35},(_,i)=>i-17),[7,6,5,4,3,2,1]] ];
 const out=[];
 for(const [left,right] of cases){const mapped=left.map(x=>(x+1)|0);const scores=[weighted(mapped),weighted([...left,...right]),weighted(mapped),left.length?-1:0,left.length?-1:0,weighted(left.filter(x=>euclidean(x,2)===0)),weighted([...left].sort((a,b)=>a-b))];out.push(scores,scores,[left,right]);}
 for(const v of [minimum,minimum+1,-65537,-9,-2,-1,0,1,2,3,7,65535,maximum,unsigned,quotient])out.push([euclidean(v,2),euclidean(v,4),euclidean(v,8),euclidean(v,-2),0,product(v,v),product(1+euclidean(v,2),v),product(v,1+euclidean(v,2)),product(euclidean(v,2),v),product(euclidean(v,4)-2,v),product(v,euclidean(v,4)-2)]);
 out.push(-2,[1,2],'left operand failure',[1,2,3]);
 return out;
}
// PureScript PR #4597 (IntZshr signed 32-bit semantics): Go's Bits.zshr (-1) 0
// returns -1 (signed 32-bit Int), while the unpatched JS FFI returns 4294967295.
// Both still test noncanonical wide Ints via quotient = (-2147483648) `div` (-1) = 2147483648.
const expectedJs=buildExpected(unsignedJs);
const expectedGo=buildExpected(unsignedGo);
const parse=s=>s.trim().split('\n').map(line=>JSON.parse(line));
function sliceGoFunc(source,name){const match=new RegExp(`(?:^|\\n)(func ${name}\\()`).exec(source);if(!match)return '';const start=match.index+(match[0].startsWith('\n')?1:0);let i=start+match[1].length-1,parens=0;for(;i<source.length;i++){if(source[i]==='(')parens++;else if(source[i]===')'){parens--;if(parens===0){i++;break;}}}const skipBrace=pos=>{let depth=0,str=false,raw=false,rune=false,line=false,block=false;for(let j=pos;j<source.length;j++){const c=source[j],n=source[j+1];if(line){if(c==='\n')line=false;continue;}if(block){if(c==='*'&&n==='/'){block=false;j++;}continue;}if(str){if(c==='\\'){j++;continue;}if(c==='"')str=false;continue;}if(raw){if(c==='`')raw=false;continue;}if(rune){if(c==='\\'){j++;continue;}if(c==="'")rune=false;continue;}if(c==='/'&&n==='/'){line=true;j++;continue;}if(c==='/'&&n==='*'){block=true;j++;continue;}if(c==='"'){str=true;continue;}if(c==='`'){raw=true;continue;}if(c==="'"){rune=true;continue;}if(c==='{')depth++;else if(c==='}'){depth--;if(depth===0)return j+1;}}return source.length;};while(i<source.length){if(source[i]==='{'){if(/(?:struct|interface)\s*$/.test(source.slice(start,i))){i=skipBrace(i);continue;}return source.slice(start,skipBrace(i));}i++;}return '';}
function emittedWorker(directory,name){for(const entry of readdirSync(directory,{withFileTypes:true})){if(entry.name==='.gopurs-cache')continue;const p=join(directory,entry.name);const found=entry.isDirectory()?emittedWorker(p,name):entry.name.endsWith('.go')?sliceGoFunc(readFileSync(p,'utf8'),name):'';if(found)return found;}return '';}
test('fold arithmetic preserves Number multiplication, Euclidean modulo, noncanonical Ints and seven array consumers',async t=>{
 assert.ok(modes.length);const workspace=createWorkspace();console.log(`Fold arithmetic fixture workspace: ${workspace}`);let complete=0;t.after(()=>{if(complete===modes.length&&process.env.GOPURS_TEST_KEEP_WORKSPACE!=='1')rmSync(workspace,{recursive:true,force:true});});
 const typedBin=join(workspace,'typed-bin');mkdirSync(typedBin);symlinkSync(findTypedCompiler(root,process.env.GOPURS_PURS),join(typedBin,'purs'));
 const env={...process.env,PATH:[typedBin,join(root,'node_modules/.bin'),process.env.PATH].join(delimiter),GOWORK:'off',GOPURS_DAEMON:'0',GOPURS_RESIDENT:'0',GOPURS_RUST:'0',GOPURS_GO_PACKAGES:'1',GOPURS_GO_PACKAGE_OVERLAY:'1',GOPURS_BUILD_MANIFEST:'1',GOPURS_PREPARE_JOBS:'2',GOPURS_PBO_JOBS:'2',GOPURS_EMIT_JOBS:'2',GOPURS_PIPELINE:'1',GOPURS_FORCE_BUILD:'1'};
 for(const k of ['GOPURS_ALLOC_PROFILE','GOPURS_COMPILER_SNAPSHOT','PPROF'])delete env[k];
 for(const [i,mode] of modes.entries())await t.test(mode.name,()=>{
  const {directory}=prepareFixture(root,workspace,join(root,'tools/fixtures/fold-arithmetic.purs'),i,corePackages(root));let sequence=0;
  const run=(label,command,args,cwd=directory)=>{console.log(`${mode.name}: ${label}`);const r=spawnSync(command,args,{cwd,env:{...env,GOPURS_JS:mode.GOPURS_JS},encoding:'utf8',timeout:120000,maxBuffer:16*1024*1024});writeFileSync(join(directory,'logs',`${sequence++}-${label}.log`),(r.stdout??'')+(r.stderr??''));assert.ifError(r.error);assert.equal(r.status,0,`${label}\n${r.stdout}\n${r.stderr}`);return r.stdout;};
  run('frontend','spago',['build','-q','--offline']);const oracle=parse(run('javascript','node',['--input-type=module','-e','import {main} from "./output/Main/index.js";main();']));assert.deepEqual(oracle,expectedJs,'frontend JS agrees with independent Number/ToInt32 and Euclidean reference');
  if(process.env.GOPURS_TEST_FRONTEND_ONLY!=='1')for(const profile of ['release','dev']){
   run(profile,process.env.GOPURS_TEST_COMPILER??join(root,'bin/gopurs'),[`--${profile}`,'--main','Main']);
   const worker=emittedWorker(join(directory,'output'),'Call_Main_weighted');if(profile==='release'){assert.match(worker,/\[\]int64/,'the canonical fold must retain its native array worker');assert.match(worker,/guardedLeft/,'the guarded product must be active in the actual fold');assert.match(worker,/guardedRight/);assert.match(worker,/IntMul/,'the out-of-range path must retain historical Number multiplication');}else{const getter=emittedWorker(join(directory,'output'),'Get_Main_weighted');assert.match(worker||getter,/indexedFold_values_|inlineFoldI_acc_/,'dev profile must retain the direct fold');}writeFileSync(join(directory,'logs',`${profile}-weighted.go.txt`),worker||emittedWorker(join(directory,'output'),'Get_Main_weighted'));
   const actual=parse(run(`${profile}-go`,'go',['run','./main'],join(directory,'output')));assert.deepEqual(actual,expectedGo,`${profile}: all complete results, replay, input arrays and operand traces agree with signed IntZshr (PR #4597) and Euclidean reference`);
  }
  complete++;
 });
});
