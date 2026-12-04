# I-f 无位置开环 PMSM App

## 用途

用电流幅值和电频率生成旋转电流给定。软件电角度定义虚拟 dq 坐标系，电流 PI 跟踪 d 轴幅值给定和 q 轴零给定。整机包括启动观察、对齐、保护、逆变器和 SPMSM 对象。对象实际转速和转子电角度用于诊断。

## 文件

| 目录 | 内容 |
| --- | --- |
| [src](src/README.md) | 可直接运行的 [SensorlessIF.slx](src/SensorlessIF.slx) |
| [parameter](parameter/README.md) | 可执行 M 参数、信号与 Scope 顺序 |
| [build_process](build_process/README.md) | 搭建、重建和操作步骤 |
| [waveform_analysis](waveform_analysis/README.md) | 默认波形、边界工况与验收 |
| [ref](ref/README.md) | 理论与示例来源 |
| [docs](docs/README.md) | 算法说明和公式推导 |

## 接口

| 名称 | 方向 | 单位 | 类型 | 采样周期 | 含义 |
| --- | --- | --- | --- | --- | --- |
| `I_ref` | Command 输入 | A | 实数标量 | 50 μs | 电流矢量幅值，取非负值 |
| `f_ref` | Command 输入 | Hz | 实数标量 | 50 μs | 电气频率，符号决定软件电角度的旋转方向 |

工况源给出这两个目标，`Startup` 负责启停、保护和给定斜坡。`CurrentLoop` 接收采样电流，`VoltageStage` 接收母线电压。结果由 Scope、`app_trace`（49 列）和 `physical_trace`（4 列）输出。

## 参数

默认电流幅值 3 A、电频率 40 Hz。4 对极电机的同步机械速度为 600 rpm。控制周期 50 μs，对象步长 10 μs。运行方法见[操作步骤](build_process/USAGE.md)。

## 验证

R2026b Update 1 中，[验证脚本](waveform_analysis/run_if_app_validation.m)的 13 项 MIL 工况和对象半步长复核通过。双给定测试分别改变电流幅值 1.25 A 至 2.75 A 和电频率 −12 Hz 至 +10 Hz，确认两路给定可独立跟踪。[已归档的分析](waveform_analysis/ANALYSIS.md)记录了 62.5 μs 控制周期版本的波形。
