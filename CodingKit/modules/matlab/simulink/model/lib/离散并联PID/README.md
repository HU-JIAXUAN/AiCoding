# DiscretePID

## 用途

`DiscretePID.slx` 包含两个 `err → u` 库块。蓝色 `Controller` 使用 Simulink 自带的离散 PID，绿色 `ManualPID` 用 Gain、Sum、Unit Delay 和 Saturation 搭建。两套都用 `UMin`、`UMax` 和 `Kaw` 设置输出限幅和积分回算。绿色区域标出了未限幅时的传递函数。

## 文件

| 文件 | 用途 |
|---|---|
| [DiscretePID.slx](src/DiscretePID.slx) | PID 库 |
| [DiscretePIDTest.slx](src/DiscretePIDTest.slx) | 一阶离散对象与闭环测试台 |
| [DiscretePIDProtected.slxp](src/DiscretePIDProtected.slxp) | 固定默认参数的受保护仿真模型 |
| [discrete_pid_parameters.m](parameter/discrete_pid_parameters.m) | 离散对象、目标极点和整定公式 |

## 接口

| 信号 | 方向 | 含义 |
|---|---|---|
| `err` | 输入 | 当前采样的误差 |
| `u` | 输出 | 当前采样的 PID 输出 |

两个端口均为标量，默认按 1 ms 更新。测试台使用无量纲 double。

## 参数

双击任一 PID 块设置增益、采样周期、限幅和回算。测试台由参数脚本初始化，默认 `Kp≈1.25806`、`Ki≈9.27419 s⁻¹`、`Kd=0`。`Ki` 使用每秒增益，块内乘采样周期得到每拍系数。 [参数说明](parameter/README.md) · [Z 域推导](docs/公式推导.md)

## 验证

打开 [DiscretePIDTest.slx](src/DiscretePIDTest.slx) 后运行，可在 `Waveforms` 查看给定、误差、控制输出和对象输出。批量验证使用 `run_discrete_pid_validation`。 [运行方法](build_process/USAGE.md) · [验证结果](waveform_analysis/ANALYSIS.md) · [返回工程入口](../../../README.md)
