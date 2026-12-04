package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_fn() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_fn)
}

var cache_Main_a gopurs_runtime.Value
var once_Main_a sync.Once

func Get_Main_a() gopurs_runtime.Value {
	once_Main_a.Do(func() {
		cache_Main_a = func() gopurs_runtime.Value {
			orig := struct {
				P_b struct {
					P_c struct {
						P_d int64
					}
				}
			}{struct {
				P_c struct {
					P_d int64
				}
			}{struct {
				P_d int64
			}{int64(2)}}}
			_ = orig
			return gopurs_runtime.RecordDict1("b", func() gopurs_runtime.Value {
				orig := orig.P_b
				_ = orig
				return gopurs_runtime.RecordDict1("c", func() gopurs_runtime.Value {
					orig := orig.P_c
					_ = orig
					return gopurs_runtime.RecordDict1("d", gopurs_runtime.Int(orig.P_d))
				}())
			}())
		}()
	})
	return cache_Main_a
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (gopurs_runtime.IntAdd(Call_Main_fn(func() gopurs_runtime.Value {
					orig := func() struct {
						P_b struct {
							P_c struct {
								P_d int64
							}
						}
					} {
						orig := Get_Main_a()
						_ = orig
						clone := struct {
							P_b struct {
								P_c struct {
									P_d int64
								}
							}
						}{}
						clone.P_b = func() struct {
							P_c struct {
								P_d int64
							}
						} {
							orig := gopurs_runtime.RecordGet(orig, "b")
							_ = orig
							clone := struct {
								P_c struct {
									P_d int64
								}
							}{}
							clone.P_c = func() struct {
								P_d int64
							} {
								orig := gopurs_runtime.RecordGet(orig, "c")
								_ = orig
								clone := struct {
									P_d int64
								}{}
								if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
									recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
									if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "d" {
										clone.P_d = recordProjection_data.V0.IntVal
										return clone
									}
								}
								clone.P_d = gopurs_runtime.RecordGet(orig, "d").IntVal
								return clone
							}()
							return clone
						}()
						return clone
					}()
					_ = orig
					return gopurs_runtime.RecordDict1("b", func() gopurs_runtime.Value {
						orig := orig.P_b
						_ = orig
						return gopurs_runtime.RecordDict1("c", func() gopurs_runtime.Value {
							orig := orig.P_c
							_ = orig
							return gopurs_runtime.RecordDict1("d", gopurs_runtime.Int(orig.P_d))
						}())
					}())
				}()).IntVal, func() struct {
					P_b struct {
						P_c struct {
							P_d int64
						}
					}
				} {
					orig := Get_Main_a()
					_ = orig
					clone := struct {
						P_b struct {
							P_c struct {
								P_d int64
							}
						}
					}{}
					clone.P_b = func() struct {
						P_c struct {
							P_d int64
						}
					} {
						orig := gopurs_runtime.RecordGet(orig, "b")
						_ = orig
						clone := struct {
							P_c struct {
								P_d int64
							}
						}{}
						clone.P_c = func() struct {
							P_d int64
						} {
							orig := gopurs_runtime.RecordGet(orig, "c")
							_ = orig
							clone := struct {
								P_d int64
							}{}
							if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
								recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
								if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "d" {
									clone.P_d = recordProjection_data.V0.IntVal
									return clone
								}
							}
							clone.P_d = gopurs_runtime.RecordGet(orig, "d").IntVal
							return clone
						}()
						return clone
					}()
					return clone
				}().P_b.P_c.P_d)) == (int64(4)) {
					__t0 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail", 4))
			}
		end_branch_0:
			return __t0
		}()
	})
	return cache_Main_main
}

func Call_Main_fn(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v_0, "b"), "c"), "d")
}
