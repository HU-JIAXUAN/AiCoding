# 模型入口

[SensorlessIF.slx](SensorlessIF.slx) 是 App 整机。先按[运行方法](../build_process/USAGE.md)初始化路径。坐标变换、电流 PI、调制及对象通过 Simulink 库链接复用。

| MATLAB Function 源文件 | 模型块 |
| --- | --- |
| [if_phase_step.m](if_phase_step.m) | `Command/PhaseStep` |
| [if_startup_update.m](if_startup_update.m) | `Startup/Update` |
| [if_startup_output.m](if_startup_output.m) | `Startup/ReadState` |
