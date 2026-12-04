function y = if_startup_output(state,enable,reset,Ts)
%IF_STARTUP_OUTPUT Gate the shaped references and publish held startup status.
% y: current command, frequency command, PWM permit, stage, fault, elapsed.
%#codegen
y = [0;0;0;state(1);state(5);state(2)*Ts];
if enable ~= 1 || reset ~= 0
    y(:) = 0;
elseif state(1) == 2 || state(1) == 3
    y(1:3) = [state(4);state(3);1];
end
end
