function summary = run_discrete_pid_validation()
%RUN_DISCRETE_PID_VALIDATION Check the scalar err-to-u PID in nine MIL cases.

analysisDir = fileparts(mfilename('fullpath'));
moduleDir = fileparts(analysisDir);
addpath(fullfile(moduleDir,'src'), fullfile(moduleDir,'parameter'), ...
    fullfile(moduleDir,'build_process'));
model = 'DiscretePIDTest';
load_system(fullfile(moduleDir,'src',[model '.slx']));

oldFileGen = Simulink.fileGenControl('getConfig');
cacheDir = tempname;
cleanup = onCleanup(@() restore_file_generation(oldFileGen,cacheDir));
Simulink.fileGenControl('set','CacheFolder',fullfile(cacheDir,'cache'), ...
    'CodeGenFolder',fullfile(cacheDir,'codegen'),'createDir',true);

base = discrete_pid_parameters();
tol = 1e-10;

cfg = base;
cfg.ClosedLoop = 0;
cfg.X0 = 0.15;
t = (0:cfg.Ts:0.2)';
err = 0.2*ones(size(t));
cases.linear_positive = simulate_case(model,cfg,t,err);
positive = cases.linear_positive.values(:,3);
linearError = max(abs(positive - (cfg.Kp*err + cfg.X0 + cfg.Ki*0.2*t)));
assert(linearError < tol,'PID:Integral','PI recurrence or output timing differs.');

cfg.X0 = -cfg.X0;
cases.linear_negative = simulate_case(model,cfg,t,-err);
assert(max(abs(cases.linear_negative.values(:,3)+positive)) < tol, ...
    'PID:Symmetry','Positive and negative responses differ.');

cfg = base;
cfg.ClosedLoop = 0;
t = (0:cfg.Ts:2)';
cases.limit_positive = simulate_case(model,cfg,t,2*ones(size(t)));
cases.limit_negative = simulate_case(model,cfg,t,-2*ones(size(t)));
assert(all(cases.limit_positive.values(:,3)==cfg.UMax) && ...
    all(cases.limit_negative.values(:,3)==cfg.UMin),'PID:Limits','Saturation limits differ.');

cfg = base;
command = 0.2*double(t>=0.1);
cases.closed_loop_linear = simulate_case(model,cfg,t,command);
linearPlant = cases.closed_loop_linear.values(:,4);
numerator = cfg.PlantInputGain * [0, cfg.Kp, cfg.Ki*cfg.Ts - cfg.Kp];
expectedPlant = filter(numerator,poly(cfg.TargetPoles),command);
closedLoopError = max(abs(linearPlant-expectedPlant));
assert(closedLoopError < tol && abs(linearPlant(end)-0.2)<1e-4, ...
    'PID:DiscreteDesign','Closed loop differs from the designed step response.');

t = (0:cfg.Ts:3)';
command = 2*double(t>=0.1 & t<1) + 0.2*double(t>=1);
cases.recovery_aw = simulate_case(model,cfg,t,command);
cfg.Kaw = 0;
cases.recovery_no_aw = simulate_case(model,cfg,t,command);
awRecovery = recovery_time(cases.recovery_aw);
noAwRecovery = recovery_time(cases.recovery_no_aw);
assert(isfinite(noAwRecovery) && awRecovery<noAwRecovery, ...
    'PID:Recovery','Back-calculation failed to shorten saturation recovery.');

cfg = base;
cfg.ClosedLoop = 0;
cfg.Kp = 0;
cfg.Ki = 0;
cfg.Kd = 0.02;
t = (0:cfg.Ts:0.3)';
err = 0.2*double(t>=0.05);
cases.derivative_step = simulate_case(model,cfg,t,err);
expectedDerivative = derivative_response(cfg,err);
derivativeError = max(abs(cases.derivative_step.values(:,3)-expectedDerivative));
assert(derivativeError < tol,'PID:Derivative','Discrete filter response differs.');

cfg.Kp = base.Kp;
cfg.Ki = base.Ki;
err = 0.5*t;
cases.pid_ramp = simulate_case(model,cfg,t,err);
expectedPid = cfg.Kp*err + cfg.Ki*cfg.Ts*[0; cumsum(err(1:end-1))] ...
    + derivative_response(cfg,err);
pidError = max(abs(cases.pid_ramp.values(:,3)-expectedPid));
assert(pidError < tol,'PID:Parallel','Parallel PID response differs.');

names = fieldnames(cases);
summary = struct('status','passed','scenario_count',numel(names), ...
    'scenario_names',{names},'sample_time_s',base.Ts,'solver','FixedStepDiscrete', ...
    'plant_pole',base.PlantPole,'plant_input_gain',base.PlantInputGain, ...
    'target_closed_loop_poles',base.TargetPoles,'closed_loop_max_error',closedLoopError, ...
    'analytic_max_error',linearError,'derivative_analytic_max_error',derivativeError, ...
    'pid_ramp_max_error',pidError,'recovery_band',0.02,'recovery_step_time_s',1, ...
    'aw_recovery_s',awRecovery,'no_aw_recovery_s',noAwRecovery, ...
    'matlab_version',version,'executed_at_utc', ...
    char(datetime('now','TimeZone','UTC','Format','yyyy-MM-dd HH:mm:ss XXX')));
save(fullfile(analysisDir,'results.mat'),'cases','summary');
fid = fopen(fullfile(analysisDir,'metrics.json'),'w','n','UTF-8');
assert(fid>=0,'PID:MetricsFile','Cannot open metrics.json.');
fileCleanup = onCleanup(@() fclose(fid));
fprintf(fid,'%s\n',jsonencode(summary,PrettyPrint=true));
disp(summary);
end

function trace = simulate_case(model,cfg,t,command)
stim.command = struct('time',[], ...
    'signals',struct('values',command,'dimensions',1));
in = Simulink.SimulationInput(model);
in = in.setVariable('pidCfg',cfg,'Workspace',model);
in = in.setVariable('pidStim',stim,'Workspace',model);
in = in.setModelParameter('StopTime',sprintf('%.15g',t(end)));
out = sim(in);
trace.time = out.pidTrace.time;
trace.values = out.pidTrace.signals.values;
trace.channels = {'command','err','u','plant_y'};
trace.cfg = cfg;
assert(isequal(size(trace.values),[numel(t),4]) && ...
    max(abs(trace.time-t))<1e-10 && all(isfinite(trace.values),'all'), ...
    'PID:Trace','Unexpected sample grid, channel count, or nonfinite value.');
end

function output = derivative_response(cfg,err)
scale = cfg.Kd/(cfg.Tf+cfg.Ts);
pole = cfg.Tf/(cfg.Tf+cfg.Ts);
output = filter(scale*[1 -1],[1 -pole],err);
end

function elapsed = recovery_time(trace)
last = find(trace.time>=1 & abs(trace.values(:,4)-0.2)>0.02,1,'last');
if isempty(last)
    elapsed = 0;
elseif last==numel(trace.time)
    elapsed = inf;
else
    elapsed = trace.time(last+1)-1;
end
end

function restore_file_generation(oldFileGen,cacheDir)
Simulink.fileGenControl('setConfig','config',oldFileGen);
if isfolder(cacheDir)
    rmdir(cacheDir,'s');
end
end
