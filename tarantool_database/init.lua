local isProd, auth_helper = pcall(require, "prod_auth")
local log = require("log")
local metrics = require('metrics')
local utils = require('utils.utils')
serverSpace = require('spaces.server_space')
processes = require('spaces.processes')
roles = require('spaces.roles')
users_space = require('spaces.users_space')
documentation = require('spaces.documentation')
valueBaseSpace = require('spaces.value_base_space')
log.info("isProd %s", isProd)

if isProd == false then
    auth_helper = {
        auth = function()
            box.schema.user.create('tarantoolAdmin', { password = '123', if_not_exists = true })
            box.schema.user.grant('tarantoolAdmin', 'super', nil, nil, { if_not_exists = true })
            -- Replication settings
            box.schema.user.create('replicator', { password = '123', if_not_exists = true })
            box.schema.user.grant('replicator', 'execute', 'role', 'replication', { if_not_exists = true })
        end,
        replication = {
            'replicator:123@tarantool1:3303',
            'replicator:123@tarantool2:3303',
            'replicator:123@tarantool3:3303',
        },
        basicAuthApi = {
            admin = "test",
        }

    }
end

---@class box
---@field cfg {read-ahead:number}
box.cfg {
    listen = 3303;
    --
    vinyl_cache = 1024 * 1024 * 1024;
    vinyl_memory = 1024 * 1024 * 1024;
    --
    replication_connect_quorum = 0,
    replication_synchro_quorum = 2;
    election_mode = 'candidate';
    election_timeout = 0.5;
    replication_timeout = 0.4;

    replication = auth_helper.replication
}

local function init()
    auth_helper.auth()

    metrics.set_global_labels({ alias = os.getenv("NodeID") })
    metrics.enable_default_metrics()
    --create spaces
    serverSpace.new()
    processes.new()
    roles.new()
    users_space.new()
    documentation.new()
    valueBaseSpace.new()
end

init()

local function tasks()
    local fiber = require('fiber')
    local function checkLeader()
        fiber.sleep(1)
        while true do
            local info = box.info;
            if info.ro and info.election.state == 'leader' then
                box.cfg { election_mode = 'voter' };
                fiber.sleep(1)
                box.cfg {
                    election_mode = 'candidate';
                    read_only = false;
                };
                log.info('setup leader')
            end
            fiber.sleep(1);
        end
    end
    leaderWorker = fiber.create(checkLeader);
    leaderWorker:name("checkLeader")
end

tasks()


local function ping()
    return {
        status = 200,
        body = box.info().election.state
    }
end

local function cluster_info()
    local info = box.info()
    return utils.response({
        node_id = info.id;
        state = info.election.state;
        leader_id = info.election.leader;
    })
end

local function box_snapshot()
    box.snapshot()
    return {
        status = 204
    }
end

local collector = metrics.http_middleware.build_default_collector('summary')

local digest = require('digest')

function basicAuthHandler(nextHandler, checkMap)
    return function (req)
        if checkMap ~= nil then
            local authorization = req.headers.authorization
            if not authorization then
                return {
                    status = 401
                }
            end

            local userpass_b64 = authorization:match("Basic%s+(.*)")
            if not userpass_b64 then
                return {
                    status = 401
                }
            end

            local userpass = digest.base64_decode(userpass_b64)
            if not userpass then
                return {
                    status = 401
                }
            end

            local username, password = userpass:match("([^:]*):(.*)")
            if not (username and password) then
                return {
                    headers = { ['content-type'] = 'application/json' },
                    status = 401
                }
            end

            if checkMap[username] ~= password then
                return {
                    status = 401
                }
            end
        end

        return nextHandler(req)
    end
end


httpd = require('http.server')
server = httpd.new('0.0.0.0', 8080, {
    display_errors = true
})
server:route({ path = '/api/ping', method = 'GET' }, metrics.http_middleware.v1(ping, collector))
server:route({ path = '/api/cluster_info', method = 'GET' }, metrics.http_middleware.v1(cluster_info, collector))
--config
server:route({ path = '/api/config/get_all_config', method = 'GET' },metrics.http_middleware.v1(serverSpace.GetAllConfigs, collector))
server:route({ path = '/api/config/get_config', method = 'POST' },metrics.http_middleware.v1(serverSpace.GetConfig, collector))
server:route({ path = '/api/config/delete_config', method = 'POST' },metrics.http_middleware.v1(serverSpace.DeleteConfig, collector))
server:route({ path = '/api/config/change_config', method = 'POST' },metrics.http_middleware.v1(serverSpace.ChangeConfig, collector))
server:route({ path = '/api/config/new_config', method = 'POST' },metrics.http_middleware.v1(serverSpace.AddConfig, collector))
--process
server:route({ path = '/api/process/get_all_processes', method = 'GET' },metrics.http_middleware.v1(processes.GetAllProcesses, collector))
server:route({ path = '/api/process/get_process', method = 'POST' },metrics.http_middleware.v1(processes.GetProcess, collector))
server:route({ path = '/api/process/delete_process', method = 'POST' },metrics.http_middleware.v1(processes.DeleteProcess, collector))
server:route({ path = '/api/process/change_process', method = 'POST' },metrics.http_middleware.v1(processes.ChangeProcess, collector))
server:route({ path = '/api/process/new_process', method = 'POST' },metrics.http_middleware.v1(processes.AddProcess, collector))
--role
server:route({ path = '/api/roles/get_all_roles', method = 'GET' },metrics.http_middleware.v1(roles.GetAllRoles, collector))
server:route({ path = '/api/roles/add_role', method = 'POST' },metrics.http_middleware.v1(roles.AddRole, collector))
server:route({ path = '/api/roles/delete_role', method = 'POST' },metrics.http_middleware.v1(roles.DeleteRole, collector))
server:route({ path = '/api/roles/change_role', method = 'POST' },metrics.http_middleware.v1(roles.ChangeRole, collector))
--user
server:route({ path = '/api/users/get_all_users', method ='GET'},metrics.http_middleware.v1(users_space.GetAllUsers, collector))
server:route({ path = '/api/users/get_user', method ='POST'},metrics.http_middleware.v1(users_space.GetUser, collector))
server:route({ path = '/api/users/add_user', method ='POST'},metrics.http_middleware.v1(users_space.AddUser, collector))
server:route({ path = '/api/users/delete_user', method ='POST'},metrics.http_middleware.v1(users_space.DeleteUser, collector))
server:route({ path = '/api/users/change_user', method ='POST'},metrics.http_middleware.v1(users_space.ChangeUser, collector))
--documentation
server:route({ path = '/api/docs/get_all_docs', method ='GET'},metrics.http_middleware.v1(documentation.GetAllDocs, collector))
server:route({ path = '/api/docs/get_doc', method ='POST'},metrics.http_middleware.v1(documentation.GetDoc, collector))
server:route({ path = '/api/docs/add_doc', method ='POST'},metrics.http_middleware.v1(documentation.AddDoc, collector))
server:route({ path = '/api/docs/delete_doc', method ='POST'},metrics.http_middleware.v1(documentation.DeleteDoc, collector))
server:route({ path = '/api/docs/change_doc', method ='POST'},metrics.http_middleware.v1(documentation.ChangeDoc, collector))
--spaces
server:route({ path = '/api/spaces/create_space', method ='POST'},metrics.http_middleware.v1(valueBaseSpace.AddSpace, collector))
server:route({ path = '/api/spaces/delete_space', method ='POST'},metrics.http_middleware.v1(valueBaseSpace.DeleteSpace, collector))

--server:route({ path = '/api/test', method = 'GET' },metrics.http_middleware.v1(kpiRatesHistory.new, collector))
server:start()

for _, val in box.space.value_base_space:pairs() do
    local space_name = 'space_' .. val.url_server .. '_' .. val.machine_name .. '_' .. val.process_name
    createFunctionsForSpace(space_name, val.process_name)
end
--Metric inner api
local http_handler = require('metrics.plugins.prometheus').collect_http
local systemPort = httpd.new('0.0.0.0', 8081)
systemPort:route({ path = '/api/box_snapshot', method = 'GET' }, metrics.http_middleware.v1(box_snapshot, collector))
systemPort:route({ path = '/metrics', method = 'GET' }, function()
    return http_handler()
end)
systemPort:start()