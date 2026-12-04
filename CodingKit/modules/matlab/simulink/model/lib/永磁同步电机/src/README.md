# PMSM Plant 模型入口

`src/` 顶层是常参数 PMSM Plant 及其测试台、发布包。高频注入、桥与电机、无感估计分别集中在三个子目录。每个库与对应的受保护发布包放在一起。

## 从常参数 Plant 开始

做电流环 Plant 时，打开 [PMSMPlant.slx](PMSMPlant.slx) 的 `Electrical`。它输入 `vd`、`vq`、`omega_e`，用两个连续积分器保存 `id`、`iq`，输出两轴电流和电磁转矩 `torque`。

整机再接 `Mechanical`。它接收电磁转矩 `torque` 和负载转矩 `load_torque`，连续积分得到机械速度和位置，由极对数换算出 `omega_e` 和 `theta_e`。实际接法可看 [MotorExperiment.slx](../../../app_models/Sensor/experiment/src/MotorExperiment.slx)，`Electrical.torque` 驱动机械，`Mechanical.omega_e` 反馈给电气。

[PMSMPlantTest.slx](PMSMPlantTest.slx) 独立驱动电气和机械两部分。测试激励的第 4 列是机械侧外加转矩。可先用零速 RL 响应和恒速电流响应核对 [dq 方程](../docs/公式推导.md) 和 [基准波形](../waveform_analysis/ANALYSIS.md)。[pmsm_parameters.m](../parameter/pmsm_parameters.m) 中是示例参数。对实际电机建模时，先核对 `Rs`、`Ld`、`Lq`、`Flux`，需要机械响应时再核对总惯量 `J` 和阻尼 `B`。

常参数库块在应用中保持库链接。调用模型的工作区提供参数，加载回调设置路径和默认值。

## 四组对象与测试台

| 可编辑库 | 配套测试台 | 物理边界与用途 |
| --- | --- | --- |
| [PMSMPlant.slx](PMSMPlant.slx) | [PMSMPlantTest.slx](PMSMPlantTest.slx) | 常参数 dq 电气和单惯量机械，状态连续。适合作为常规电流环和整机的建模基线。 |
| [PMSMHighFrequencyPlant.slx](高频注入/PMSMHighFrequencyPlant.slx) | [PMSMHighFrequencyPlantTest.slx](高频注入/PMSMHighFrequencyPlantTest.slx) | `HFPMSM` 接收 αβ 电压和负载转矩，内部连续积分，带合成的非线性磁链，用于高频注入和磁极辨识。[参数与接口](../parameter/HF_PARAMETERS.md) |
| [PMSMBridgePlant.slx](桥与电机/PMSMBridgePlant.slx) | [PMSMBridgePlantTest.slx](桥与电机/PMSMBridgePlantTest.slx) | `BridgeMotor` 接收占空比、桥模式和负载转矩。平均 PWM、关断二极管和常参数电机一起按 `cfg.Ts` 推进，默认 5 µs，母线电压由配置给定。[参数与采样时序](../parameter/BRIDGE_PARAMETERS.md) |
| [PMSMBridgeBusPlant.slx](桥与电机/PMSMBridgeBusPlant.slx) | [PMSMBridgeBusPlantTest.slx](桥与电机/PMSMBridgeBusPlantTest.slx) | `BridgeBusMotor` 复用同一套桥和电机方程，增加 `bus_voltage` 输入，母线电压可在运行时变化。[参数与接口](../parameter/BRIDGE_BUS_PARAMETERS.md) |

## MATLAB 函数

- 高频对象由 [pmsm_hf_dynamics.m](高频注入/pmsm_hf_dynamics.m) 计算连续状态导数，[pmsm_hf_output.m](高频注入/pmsm_hf_output.m) 从内部状态计算真实角度和电流等输出。对象通过 Mask 提供参数。
- 两个桥模型共用 [pmsm_bridge_step.m](桥与电机/pmsm_bridge_step.m) 和 [pmsm_bridge_output.m](桥与电机/pmsm_bridge_output.m)。[bridge_bus_settings.m](桥与电机/bridge_bus_settings.m) 用外部母线电压替换配置向量的第 9 项。
- [pmsm_sensorless_step.m](无感估计/pmsm_sensorless_step.m) 和 [pmsm_sensorless_measurement.m](无感估计/pmsm_sensorless_measurement.m) 供无位置估计器使用，分别计算四状态 Euler 预测和电流测量及各自的雅可比矩阵。状态由估计器持有。[参数与接口](../parameter/SENSORLESS_PARAMETERS.md)

高频和桥模型在构建时把计算函数嵌入 MATLAB Function 块。改动计算 `.m` 后，用[相应的构建流程](../build_process/README.md)在独立副本重建 `.slx`。桥模型的参数文件可由初始化或运行器重新加载。

## 受保护模型

| 发布包 | 来源库块 |
| --- | --- |
| [PMSMPlant_ElectricalProtected.slxp](PMSMPlant_ElectricalProtected.slxp) | `PMSMPlant/Electrical` |
| [PMSMPlant_MechanicalProtected.slxp](PMSMPlant_MechanicalProtected.slxp) | `PMSMPlant/Mechanical` |
| [PMSMHighFrequencyPlantProtected.slxp](高频注入/PMSMHighFrequencyPlantProtected.slxp) | `PMSMHighFrequencyPlant/HFPMSM` |
| [PMSMBridgePlantProtected.slxp](桥与电机/PMSMBridgePlantProtected.slxp) | `PMSMBridgePlant/BridgeMotor` |
| [PMSMBridgeBusPlantProtected.slxp](桥与电机/PMSMBridgeBusPlantProtected.slxp) | `PMSMBridgeBusPlant/BridgeBusMotor` |

端口、参数快照与重放结果见[发布契约](../../../../docs/interfaces/PROTECTED_MODELS.md)。更多用法见[模块入口](../README.md)。
