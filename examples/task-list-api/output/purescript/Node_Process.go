package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Node_Process_lookupEnv() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(k_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Node_Process_lookupEnv(k_0_box.StrVal())
	})
}

func Get_Node_Process_exit_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(code_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Node_Process_exit_prime_(code_0_box.IntVal)
	})
}

func Get_Node_Process_exit_prime___3720979425() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(code_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Node_Process_exit_prime___3720979425(code_0_box.IntVal)
	})
}

func Call_Node_Process_lookupEnv(k_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		a_prime__1_0 := gopurs_runtime.Apply(Get_Node_Process_unsafeGetEnv(), gopurs_runtime.Value{})
		_ = a_prime__1_0
		return func() gopurs_runtime.Value {
			_v := func(_m gopurs_runtime.Value, _k string) struct {
				V0 gopurs_runtime.Value
				V1 bool
			} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{_v, _ok} }(a_prime__1_0, k_0)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Call_Node_Process_exit_prime_(code_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.UncurriedApp(Get_Node_Process_exitImpl(), gopurs_runtime.Int(code_0))
	})
}

func Call_Node_Process_exit_prime___3720979425(code_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.UncurriedApp(Get_Node_Process_exitImpl(), gopurs_runtime.Int(code_0))
	})
}

func Get_Node_Process_abortImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_AbortImpl
}

func Get_Node_Process_argv() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Argv
}

func Get_Node_Process_argv0() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Argv0
}

func Get_Node_Process_channelRefImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ChannelRefImpl
}

func Get_Node_Process_channelUnrefImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ChannelUnrefImpl
}

func Get_Node_Process_chdirImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ChdirImpl
}

func Get_Node_Process_clearUncaughtExceptionCaptureCallback() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ClearUncaughtExceptionCaptureCallback
}

func Get_Node_Process_config() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Config
}

func Get_Node_Process_connected() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Connected
}

func Get_Node_Process_cpuUsage() gopurs_runtime.Value {
	return _Gopurs_Node_Process_CpuUsage
}

func Get_Node_Process_cpuUsageDiffImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_CpuUsageDiffImpl
}

func Get_Node_Process_cwd() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Cwd
}

func Get_Node_Process_debugPort() gopurs_runtime.Value {
	return _Gopurs_Node_Process_DebugPort
}

func Get_Node_Process_disconnectImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_DisconnectImpl
}

func Get_Node_Process_execArgv() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ExecArgv
}

func Get_Node_Process_execPath() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ExecPath
}

func Get_Node_Process_exit() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Exit
}

func Get_Node_Process_exitImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ExitImpl
}

func Get_Node_Process_getEnv() gopurs_runtime.Value {
	return _Gopurs_Node_Process_GetEnv
}

func Get_Node_Process_getExitCodeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_GetExitCodeImpl
}

func Get_Node_Process_getGidImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_GetGidImpl
}

func Get_Node_Process_getTitle() gopurs_runtime.Value {
	return _Gopurs_Node_Process_GetTitle
}

func Get_Node_Process_getUidImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_GetUidImpl
}

func Get_Node_Process_hasUncaughtExceptionCaptureCallback() gopurs_runtime.Value {
	return _Gopurs_Node_Process_HasUncaughtExceptionCaptureCallback
}

func Get_Node_Process_killImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_KillImpl
}

func Get_Node_Process_killIntImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_KillIntImpl
}

func Get_Node_Process_killStrImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_KillStrImpl
}

func Get_Node_Process_memoryUsage() gopurs_runtime.Value {
	return _Gopurs_Node_Process_MemoryUsage
}

func Get_Node_Process_memoryUsageRss() gopurs_runtime.Value {
	return _Gopurs_Node_Process_MemoryUsageRss
}

func Get_Node_Process_nextTickCbImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_NextTickCbImpl
}

func Get_Node_Process_nextTickImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_NextTickImpl
}

func Get_Node_Process_pid() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Pid
}

func Get_Node_Process_platformStr() gopurs_runtime.Value {
	return _Gopurs_Node_Process_PlatformStr
}

func Get_Node_Process_ppid() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Ppid
}

func Get_Node_Process_process() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Process
}

func Get_Node_Process_resourceUsage() gopurs_runtime.Value {
	return _Gopurs_Node_Process_ResourceUsage
}

func Get_Node_Process_sendCbImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SendCbImpl
}

func Get_Node_Process_sendImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SendImpl
}

func Get_Node_Process_sendOptsCbImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SendOptsCbImpl
}

func Get_Node_Process_sendOptsImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SendOptsImpl
}

func Get_Node_Process_setEnvImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SetEnvImpl
}

func Get_Node_Process_setExitCodeImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SetExitCodeImpl
}

func Get_Node_Process_setTitleImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SetTitleImpl
}

func Get_Node_Process_setUncaughtExceptionCaptureCallbackImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_SetUncaughtExceptionCaptureCallbackImpl
}

func Get_Node_Process_stderr() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Stderr
}

func Get_Node_Process_stderrIsTTY() gopurs_runtime.Value {
	return _Gopurs_Node_Process_StderrIsTTY
}

func Get_Node_Process_stdin() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Stdin
}

func Get_Node_Process_stdinIsTTY() gopurs_runtime.Value {
	return _Gopurs_Node_Process_StdinIsTTY
}

func Get_Node_Process_stdout() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Stdout
}

func Get_Node_Process_stdoutIsTTY() gopurs_runtime.Value {
	return _Gopurs_Node_Process_StdoutIsTTY
}

func Get_Node_Process_unsafeGetEnv() gopurs_runtime.Value {
	return _Gopurs_Node_Process_UnsafeGetEnv
}

func Get_Node_Process_unsetEnvImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Process_UnsetEnvImpl
}

func Get_Node_Process_uptime() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Uptime
}

func Get_Node_Process_version() gopurs_runtime.Value {
	return _Gopurs_Node_Process_Version
}
