function next = if_startup_update(state,u,s)
%IF_STARTUP_UPDATE Observation, alignment, reference ramps and fault latch.
% state: stage, ticks, frequency, current, fault, low ticks.
% u: current ref, electrical Hz, enable, reset, current norm, terminal V, bus V.
% s uses the OpenLoopDrive parameter vector layout.
%#codegen
next = state;
if (isfinite(u(3)) && u(3) == 0) || (isfinite(u(4)) && u(4) == 1)
    next(:) = 0;
    return
end
if state(1) == 7
    return
end
fault = 0;
if ~all(isfinite(u)) || u(1) < 0 || u(5) < 0 || u(6) < 0 || u(7) <= 0 || u(3) ~= 1 || u(4) ~= 0
    fault = 2;
elseif u(5) > s(17)
    fault = 1;
else
    next(2) = state(2) + 1;
    switch state(1)
        case 0
            next(1:2) = [1;0];
        case 1
            next(6) = 0;
            if u(6) <= s(6) && u(5) <= s(7)
                next(6) = state(6) + 1;
            end
            if next(6) >= s(5)
                next(1:2) = [2;0];
            elseif next(2) >= s(8)
                fault = 3;
            end
        case 2
            next(4) = min(u(1),s(11))*min(next(2)/s(10),1);
            if next(2) >= s(9)
                next(1:2) = [3;0];
            end
        case 3
            frequency = min(max(u(2),-s(3)),s(3));
            next(3) = slew(state(3),frequency,s(4)*s(1));
            next(4) = slew(state(4),u(1),s(13)*s(1));
        otherwise
            fault = 4;
    end
end
if fault ~= 0
    next(1) = 7;
    next(3:4) = 0;
    next(5) = fault;
end
end

function value = slew(previous,target,step)
value = previous + min(max(target-previous,-step),step);
end
