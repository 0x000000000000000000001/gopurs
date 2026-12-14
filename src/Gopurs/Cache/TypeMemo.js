// Handwritten FFI for Gopurs.Cache.TypeMemo; keep in sync with the .purs foreign imports.
export const create = () => new Map();
export const lookup = memo => value => () => memo.get(value) ?? -1;
export const insert = memo => value => index => () => { memo.set(value, index); };
export const markBit = memo => value => bit => {
  const prev = memo.get(value) ?? 0;
  if ((prev & bit) !== 0) return true;
  memo.set(value, prev | bit);
  return false;
};
