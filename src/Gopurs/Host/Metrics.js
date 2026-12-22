// Handwritten FFI for Gopurs.Host.Metrics; keep in sync with the .purs foreign imports.
// Like polypurs's Bench clock, use monotonic elapsed time, never Date.now().
import { performance } from "node:perf_hooks";

let quietMode = process.env.GOPURS_QUIET === "1";
let verboseMode = process.env.GOPURS_VERBOSE === "1";

export const now = () => performance.now();

// No-op: only the Go backend samples memory allocations for profiling.
export const setMemProfileRate = (rate) => () => {};

export const setVerbosity = (quiet) => (verbose) => () => {
  quietMode = Boolean(quiet);
  verboseMode = Boolean(verbose);
  if (quietMode) process.env.GOPURS_QUIET = "1";
  else delete process.env.GOPURS_QUIET;
  if (verboseMode) process.env.GOPURS_VERBOSE = "1";
  else delete process.env.GOPURS_VERBOSE;
};

export const isQuiet = () => quietMode;

export const isVerbose = () => verboseMode;

