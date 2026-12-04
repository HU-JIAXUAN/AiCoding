# I-f 参数与信号

## 配置参数

默认值来自 [if_app_parameters.m](if_app_parameters.m)，工况参数来自 [if_app_validation_parameters.m](if_app_validation_parameters.m)。载入时把结构体和刺激量写入 Model Workspace；测试覆盖通过 SimulationInput 注入。

| M 字段 | 默认值与单位 | 用途 |
| --- | --- | --- |
| motorCfg.Rs / Ld / Lq | 0.5 Ω / 0.001 H / 0.001 H | SPMSM 定子相电阻与两轴电感 |
| motorCfg.Flux / PolePairs | 0.035 Wb / 4 | 永磁磁链 ψm / 极对数 P |
| motorCfg.J / B | 0.0005 kg·m² / 0.001 N·m·s/rad | 惯量 / 旋转黏性阻尼；B 是代码字段，公式用局部符号 b_rot |
| motorCfg.Id0 / Iq0 / Speed0 / Position0 | 0 A / 0 A / 0 rad/s / 0 rad | 初始电流、机械速度和电角度 |
| openLoopCfg.Ts / Kind / Theta0 | 50 μs / 1 / 0 rad | 控制周期、App 类型、软件初相 |
| openLoopCfg.MaximumFrequency / FrequencySlew | 80 Hz / 40 Hz/s | 双向频率限幅和斜率 |
| openLoopCfg.ObserveTime / ObserveTimeout | 0.05 / 0.5 s | 低电压、低电流持续确认和最长观察时间 |
| openLoopCfg.StartVoltageMaximum / StartCurrentMaximum | 0.25 V / 0.2 A | 启动观察门限 |
| openLoopCfg.AlignTime / AlignRampTime | 0.25 / 0.1 s | 零频率对齐及幅值爬坡 |
| openLoopCfg.AlignAmplitude / AmplitudeSlew | 2 A / 40 A/s | 对齐幅值上限及运行幅值斜率 |
| openLoopCfg.RunAmplitude | 3 A | 默认工况的电流幅值目标，填入第 6 列 |
| openLoopCfg.CurrentTrip | 12 A | 采样电流幅值过限闭锁 |
| powerCfg.Vdc / MinDuty | 48 V / 0.02 | 实际默认母线及对称占空比留量 |
| experimentCfg.Duration / Step | 2 s / 10 μs | 仿真时长、顶层固定步长，也是桥和电机的更新周期 |
| experimentCfg.Frequency / LoadTorque / LoadTime / LogPeriod | 40 Hz / 0.05 N·m / 1.5 s / 1 ms | 默认频率、阶跃负载、阶跃时刻、导出最小间隔 |

currentCfg 使用 500 Hz 标称带宽，Kpd=Kpq=3.14159 V/A，Kid=Kiq=1570.796 V/(A·s)，Kaw=20000 1/s。更换电机时用 current_parameters(motorCfg) 生成增益并保留本 App 的 Ts 和跟踪系数。模型与工作区参数的加载方法见[运行说明](../build_process/USAGE.md)。

`powerCfg.Vdc` 是输入工况默认实际母线。`inverterCfg.Vdc=1` 是归一化调制底数；实际母线从第 5 列进入调制分母与桥对象，电压限幅使用同一个实际值。

## 输入信号

| 工况列 | 信号 | 单位与语义 |
| --- | --- | --- |
| 1 | f_ref | Hz，带符号电频率目标 |
| 2 | enable | 逻辑，0 禁能 |
| 3 | reset | 逻辑，复位并关断门极 |
| 4 | load_torque | N·m，正转阻力为正，反转阻力为负 |
| 5 | bus_voltage | V，实际母线 |
| 6 | I_ref | A，非负电流矢量幅值目标 |

## 过程变量

`Startup` 根据电流和端电压做观察与保护，并把整形后的电流幅值和电频率送给 `Command`。`Command` 积分得到软件电角度。当两个给定都为零时恢复软件初相。实际转子电角度 θr 与机械角速度 ωr 进入诊断记录。阶段 0 待机、1 观察、2 对齐、3 运行、7 故障。故障 0 无、1 过流、2 输入非法、3 观察超时、4 内部阶段非法。禁能或复位立即关断门极，对象状态继续随仿真演化。

## 输出信号

| app_trace 列 | 字段顺序 | 单位 |
| --- | --- | --- |
| 1–5 | frequency_ref, enable, reset, load_torque, bus_voltage | Hz / 逻辑 / 逻辑 / N·m / V |
| 6–13 | theta_control, frequency_control, amplitude, pwm_enable, stage, fault, elapsed, amplitude_limited | rad / Hz / A / 逻辑 / 枚举 / 枚举 / s / 逻辑 |
| 14–15 | current_ab（采样后的 iα、iβ） | A |
| 16–18 | speed_mechanical, theta_true, torque | rad/s / rad / N·m |
| 19–21 | phase_current（a/b/c） | A |
| 22–24 | voltage_ab（α/β）, dc_current | V / V / A |
| 25–28 | magnetic_energy, kinetic_energy, bridge_loss, equation_residual | J / J / W / W |
| 29–30 | current_virtual_dq | A |
| 31–36 | voltage_request, voltage_limited, voltage_residual（各 d/q 两列） | V |
| 37–39 | duty（a/b/c） | 无量纲 |
| 40–43 | voltage_scale, bridge_mode, current_norm, terminal_voltage_norm | 无量纲 / 枚举 / A / V |
| 44–49 | current_reference, current_error, integral（各 d/q 两列） | A / A / V |

`physical_trace` 是对象快采样，列 1–4 分别为电流矢量幅值 A、机械速度 rad/s、电磁转矩 N·m、方程功率残差 W。仿真工况检查用原始序列；波形 CSV 仅用于浏览，首列是时间 s。

## Scope 通道

每组 Scope 是一个 Mux 向量端口。下表按向量元素编号，时间轴为 s。观察组显示对象原始幅值，启动逻辑读取 50 μs 保持值。

| Scope 块 | 通道顺序与单位 |
| --- | --- |
| `SpeedScope` | 1: 软件电频率 Hz；2: 同步机械参考 rad/s；3: 对象实际机械速度 rad/s |
| `AngleScope` | 1: 软件电角度 rad；2: 对象实际转子电角度 rad；3: 两者环绕相位差 rad |
| `CurrentScope` | 1–2: 对象实际 iα、iβ A（快步长）；3–4: 虚拟 d/q 电流 A；5: 对象电流矢量幅值 A（快步长） |
| `VoltageScope` | 1–2: 虚拟 dq 请求 V；3–4: 虚拟 dq 限幅后 V；5–6: 对象端实际 αβ 电压 V；7: 限幅比例 |
| `DutyScope` | 1–3: a/b/c 占空比；4: 桥模式（0关断/续流，1平均PWM） |
| `StatusScope` | 1: 使能；2: 复位；3: PWM允许；4: 阶段；5: 故障码；6: 固定为 0，保留既有记录字段 |
| `ObservationScope` | 1: 实际电流幅值 A；2: 实际端电压幅值 V；3: 当前阶段计时 s |
| `AmplitudeScope` | 1: 软件给定幅值 A；2: 软件电频率 Hz |
| `CurrentTrackingScope` | 1–2: 虚拟 d/q 给定 A；3–4: 实测虚拟 d/q A；5–6: 给定减实测 A；7–8: 两轴 PI 积分状态 V |

符号、含义和单位按[工程符号表](../../../../../docs/userdocs/符号定义表.md)；Hz、软件坐标和 b_rot 为本 App 局部量。
