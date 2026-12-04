function [theta,next] = if_phase_step(state,I_ref,f_ref,settings)
%IF_PHASE_STEP Integrate electrical frequency at the command sample time.
%#codegen
theta = state;
if I_ref == 0 && f_ref == 0
    theta = settings(2);
end
next = mod(theta + 2*pi*settings(1)*f_ref + pi,2*pi) - pi;
end
