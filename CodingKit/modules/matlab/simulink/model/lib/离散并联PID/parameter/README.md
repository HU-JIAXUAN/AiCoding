# DiscretePID 参数与信号

## 配置参数

[discrete_pid_parameters.m](discrete_pid_parameters.m) 定义测试对象和闭环极点，按 [Z 域设计](../docs/公式推导.md#2-配置闭环极点) 求默认控制参数。

| 字段 | 默认值 | 含义 |
|---|---:|---|
| `Kp` | 1.25806 | 比例增益 |
| `Ki` | 9.27419 s⁻¹ | 把每拍积分系数除以 `Ts` 后填入的掩码值 |
| `Kd` | 0 s | 滤波微分增益 |
| `Tf` | 0.01 s | 滤波参数，块内系数 `N=1/Tf` |
| `Ts` | 0.001 s | 对象和 PID 的采样周期 |
| `UMin` / `UMax` | −1 / 1 | 输出上下限 |
| `X0` | 0 | 初始积分贡献 |
| `Kaw` | 20 s⁻¹ | 回算增益，0 关闭回算 |
| `PlantPole` | 0.9876 | 测试台对象极点 |
| `PlantInputGain` | 0.0124 | 测试台对象每拍输入系数 |
| `TargetPoles` | [0.995, 0.977] | 默认 PI 的目标闭环极点 |
| `ClosedLoop` | 1 | 测试台负反馈开关，0 时给定直接作为误差 |

修改默认值后，重新打开测试台或执行 `initialize_discrete_pid_test("DiscretePIDTest")`。默认给定由 [pid_test_parameters.m](pid_test_parameters.m) 提供。 [运行方法](../build_process/USAGE.md)

## 输入信号

`err` 是误差标量。测试台闭环模式下取给定减对象输出。

## 过程变量

PID 块内部保存积分和微分滤波状态。`Ts*Ki` 是每拍积分系数，`Ts*Kaw` 是每拍回算系数。

## 输出信号

`u` 是 PID 输出，范围为 `UMin` 到 `UMax`。

## Scope 通道

Scope 和 `out.pidTrace.signals.values` 使用同一列顺序。

| 列 | 信号 |
|---|---|
| 1 | `command`，给定 |
| 2 | `err`，控制器输入 |
| 3 | `u`，控制器输出 |
| 4 | `plant_y`，对象输出 |

## 原书符号与工程标识

| 原书符号 | 工程标识 | 工程单位 | 单位换算 |
|---|---|---|---|
| $K_p$ | `Kp` | 1 | 无量纲台架 |
| $K_i$ | `Ki` | s⁻¹ | 乘 $T_s$ 得每拍系数 |
| $K_d$ | `Kd` | s | 无量纲台架 |
| $T_s$ | `Ts` | s | 1 ms 等于 0.001 s |
