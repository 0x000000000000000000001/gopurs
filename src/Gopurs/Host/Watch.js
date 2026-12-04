// Handwritten FFI for Gopurs.Host.Watch (JS fallback).
import { statSync } from "node:fs";

export const waitForSourceChange = paths => _pollMs => () => {
  const snap = () => paths.map(p => {
    try {
      const s = statSync(p);
      return `${s.mtimeMs}:${s.size}`;
    } catch {
      return "";
    }
  });
  void snap();
  return false;
};
