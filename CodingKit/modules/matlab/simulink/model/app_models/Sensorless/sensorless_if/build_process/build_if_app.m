function build_if_app(outputModule)
%BUILD_IF_APP Assemble the standalone App from shared linked libraries.
module=fileparts(fileparts(mfilename('fullpath')));
if nargin==0,outputModule=module;end
root=fileparts(fileparts(fileparts(fileparts(module))));addpath(fullfile(root,'docs','scripts'),fullfile(module,'parameter'));
model='SensorlessIF';
assert(~bdIsLoaded(model),'Close SensorlessIF before building.');
source=fullfile(module,'src',[model '.slx']);
configuration=[];
if isfile(source)
    load_system(source);
    closeSource=onCleanup(@()close_system(model,0));
    configuration=copy(getActiveConfigSet(model));
    clear closeSource
end
build_open_loop_app('if',outputModule,configuration);
end
