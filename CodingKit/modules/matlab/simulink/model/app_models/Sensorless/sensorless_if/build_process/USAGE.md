# 运行、调参与观察

在 MATLAB 中将当前文件夹切到工程根目录 `simulink`，执行：

```matlab
addpath(fullfile(pwd,'docs','scripts'))
initialize_motor_paths
open_system('SensorlessIF')
```

点击 Run。双击 `SpeedScope` 看软件频率对应的同步速度与真实机械速度，`AngleScope` 看环绕相位差，`StatusScope` 看阶段与故障。再看 CurrentTrackingScope 的给定、反馈和积分。

修改 [参数 M](../parameter/if_app_parameters.m)后，在当前模型执行 `initialize_if_app('SensorlessIF')` 再运行。临时工况建议只改结构体，不改模型：

```matlab
p = if_app_parameters();
p.experimentCfg.Frequency = 20;
p.openLoopCfg.RunAmplitude = 2.5;
r = run_if_app_case(p);
plot(r.time,r.trace(:,r.columns.speed_mechanical));
xlabel('Time (s)'); ylabel('Mechanical speed (rad/s)');
```

要重跑全部工况，从工程根目录执行下列命令；它会刷新[结果目录](../waveform_analysis/README.md)。

```matlab
addpath(fullfile(pwd,'model','app_models','Sensorless','sensorless_if','waveform_analysis'))
run_if_app_validation()
```

电流幅值和带符号电频率也可以独立随时间变化。用 `s = open_loop_app_stimulus(p)` 生成默认工况，编辑 `s.signals.values` 的第 6 列和第 1 列，再调用 `run_if_app_case(p,s)`。

若需从 M 重建，先关闭本 App，再用 `build_if_app(outputFolder)` 输出到一个未放置 `SensorlessIF.slx` 的目录。构建读取当前源模型保存的活动配置，输出 `src/SensorlessIF.slx` 和 `build_process/model_diagram.png`。
