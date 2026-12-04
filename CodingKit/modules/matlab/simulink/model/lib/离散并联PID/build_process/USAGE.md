# DiscretePID 运行与调参

1. 打开 [DiscretePIDTest.slx](../src/DiscretePIDTest.slx)，点击 Run。
2. 打开 `Waveforms`，按给定、误差、PID 输出、对象输出的顺序查看四路信号。
3. 要观察单独的 PID，把 `pidCfg.ClosedLoop` 改为 0，此时 `command` 直接成为 `err`。

长期参数改 [discrete_pid_parameters.m](../parameter/discrete_pid_parameters.m)。给定改 [pid_test_parameters.m](../parameter/pid_test_parameters.m)。保存后重新加载测试台，或执行 `initialize_discrete_pid_test("DiscretePIDTest")`。

批量验证从 MATLAB 执行下列命令。

~~~matlab
moduleDir = "F:/Study/AI/AiCoding/CodingKit/modules/matlab/simulink/model/lib/离散并联PID";
addpath(fullfile(moduleDir,"waveform_analysis"));
summary = run_discrete_pid_validation();
~~~

单次仿真的 `out.pidTrace` 和批量数据的 `cases.<工况>.values` 都按同一顺序存四列。 [参数与通道](../parameter/README.md) · [验证结果](../waveform_analysis/ANALYSIS.md)
