# DiscretePID 逐拍计算

`Controller` 的结构是 `err → PID(z) → u`。PID 配置为并联、离散、Forward Euler 积分和 Backward Euler 微分滤波，输出限幅采用回算。

~~~text
v[k] = Kp*err[k] + x_i[k] + x_d[k]
u[k] = clamp(v[k], UMin, UMax)
x_i[k+1] = x_i[k] + Ts*(Ki*err[k] + Kaw*(u[k]-v[k]))
~~~

默认对象和目标极点由参数脚本给定。 [Z 域整定与微分公式](../docs/公式推导.md) · [接线](STEPS.md)
