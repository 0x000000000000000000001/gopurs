// Match bin/gopurs so a clean campaign rebuilds the executable it will run.
export function compilerBuildScript(env = process.env) {
  return env.GOPURS_JS === "1" ? "build" : "build:native";
}
