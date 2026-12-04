# DiscretePID 模型文件

| 文件 | 接口与用途 |
|---|---|
| [DiscretePID.slx](DiscretePID.slx) | 内置 `Controller` 与基本块 `ManualPID`，均为 `err → u` |
| [DiscretePIDTest.slx](DiscretePIDTest.slx) | 链接 `DiscretePID/Controller` 的闭环测试台 |
| [DiscretePIDProtected.slxp](DiscretePIDProtected.slxp) | `Controller` 的受保护模型，`err → u` |

[模块 README](../README.md) · [受保护模型接入](../../../../docs/interfaces/PROTECTED_MODELS.md)
