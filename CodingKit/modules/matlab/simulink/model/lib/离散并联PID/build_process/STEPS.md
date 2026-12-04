# DiscretePID 接线

## PID 库

`Controller` 中依次连接 Inport `err`、Discrete PID Controller 和 Outport `u`。内部 PID 使用并联结构，步长取掩码 `Ts`，积分用 Forward Euler，微分滤波用 Backward Euler。`Kp`、`Ki`、`Kd` 和 `1/Tf` 分别绑定块内 `P`、`I`、`D`、`N`。

内部限幅使用 `UMin` 和 `UMax`，回算 `Kb` 绑定 `Kaw`，积分初值取 `X0`。

## 测试台

`DiscretePIDTest` 将给定与对象反馈之差接到 `PIDUnderTest`。后者从 `DiscretePID/Controller` 链接。对象用 Unit Delay 实现 `y[k+1]=a*y[k]+b*u[k]`，$a$、$b$ 取参数脚本中的离散系数。

固定步长为 `pidCfg.Ts`。`TraceChannels` 按 `command`、`err`、`u`、`plant_y` 采集四列，同时接 Scope 和 `pidTrace`。 [运行方法](USAGE.md) · [参数](../parameter/README.md)
