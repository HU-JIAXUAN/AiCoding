function cfg = discrete_pid_parameters()
%DISCRETE_PID_PARAMETERS Design the nominal MIL controller in the z domain.
cfg.Ts = 1.0e-3;

% Nominal difference equation: y(k+1) = a*y(k) + b*u(k).
cfg.PlantPole = 0.9876;
cfg.PlantInputGain = 1 - cfg.PlantPole;
cfg.TargetPoles = [0.995, 0.977];

% Match the closed-loop denominator for G(z)=b/(z-a) and K(z)=Kp+gI/(z-1).
cfg.Kp = (1 + cfg.PlantPole - sum(cfg.TargetPoles)) / cfg.PlantInputGain;
integralStepGain = prod(1 - cfg.TargetPoles) / cfg.PlantInputGain;
cfg.Ki = integralStepGain / cfg.Ts;

% The nominal controller is PI. Specify the optional D filter by its pole.
derivativePole = 10/11;
cfg.Tf = cfg.Ts * derivativePole / (1 - derivativePole);
cfg.Kd = 0.0;

cfg.UMin = -1.0;
cfg.UMax = 1.0;
cfg.X0 = 0.0;
cfg.Kaw = 0.02 / cfg.Ts;  % Discrete back-calculation gain per sample.
cfg.ClosedLoop = 1.0;
end
