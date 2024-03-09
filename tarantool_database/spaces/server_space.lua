local utils = require('utils.utils')
local ServerSpace = {}

function ServerSpace.new()
    local server_space = box.schema.create_space('server_space', { engine = 'vinyl', format = {
        { name = 'url_server', type = 'string', is_nullable = false },
        { name = 'process_name', type = 'string', is_nullable = false },
        { name = 'log_name_server', type = 'string', is_nullable = true },
        { name = 'password_server', type = 'string', is_nullable = true },
        { name = 'machine_name', type = 'string', is_nullable = false },
        { name = 'mode_basic', type = 'boolean', is_nullable = false }
    }, if_not_exists = true, field_count = 6, is_sync = true })

    server_space:create_index('primary', {
        type = 'tree',
        parts = { 'url_server', 'machine_name' },
        unique = true,
        if_not_exists = true
    })
    server_space:create_index('process_name_idx', {
        type = 'tree',
        parts = { 'process_name' },
        unique = false,
        if_not_exists = true
    })
end

function ServerSpace.GetAllConfigs()
    local out = {}
    for _, item in box.space.server_space.index.primary:pairs({}, { full_scan = true }) do
        table.insert(out, {
            url_server = item.url_server,
            process_name = item.process_name,
            log_name_server = item.log_name_server,
            password_server = item.password_server,
            machine_name = item.machine_name,
            mode_basic = item.mode_basic
        })
    end
    return utils.responseRaw(out)
end

--- @param request {url_server: string, machine_name: string}
function ServerSpace.DeleteConfig(request)
    local req = request:json()
    local url_server = req.url_server
    if url_server == nil or #url_server == 0 then
        return utils.responseError("empty url_server", 402)
    end
    local machine_name = req.machine_name
    if machine_name == nil or #machine_name == 0 then
        return utils.responseError("empty machine_name", 402)
    end
    local config_for_delete = box.space.server_space:get { url_server, machine_name }
    if config_for_delete == nil or #config_for_delete == 0 then
        return utils.responseError("config not found", 404)
    else
        box.begin()
        box.space.server_space:delete(config_for_delete.url_server, machine_name)
        box.commit()
        return utils.responseRaw(nil)
    end
end

--- @param request {url_server_old: string, machine_name_old: string, url_server: string, machine_name: string, log_name_server: string, password_server: string, process_name: string, mode_basic: string}
function ServerSpace.ChangeConfig(request)
    local req = request:json()
    local url_server_old = req.url_server_old
    if url_server_old == nil or #url_server_old == 0 then
        return utils.responseError("empty url_server_old", 402)
    end
    local machine_name_old = req.machine_name_old
    if machine_name_old == nil or #machine_name_old == 0 then
        return utils.responseError("empty machine_name_old", 402)
    end
    local config_for_change = box.space.server_space:get { url_server_old, machine_name_old }
    if config_for_change == nil or #config_for_change == 0 then
        return utils.responseError("config not found", 404)
    end
    local log_name = req.log_name_server
    local password = req.password_server
    local process = req.process_name
    local url_server = req.url_server
    local machine_name = req.machine_name
    local mode = req.mode_basic
    if mode == nil then
        mode = config_for_change.mode_basic
    end
    if mode == true then
        if log_name == nil then
            log_name = config_for_change.log_name_server
        end
        if password == nil then
            password = config_for_change.password
        end
        if log_name == nil or password == nil then
            return utils.responseError("empty log_name_server or password_server for mode_basic = true", 402)
        end
    else
        log_name = nil
        password = nil
    end
    if url_server == nil then
        url_server = config_for_change.url_server
    end
    if machine_name == nil then
        machine_name = config_for_change.machine_name
    end
    if process == nil then
        process = config_for_change.process_name
    end
    if box.space.processes:get { process } == nil then
        return utils.responseError("process not found", 404)
    else
        if box.space.server_space:get { url_server, machine_name } ~= nil then
            return utils.responseError("duplicate config", 402)
        end
        box.begin()
        box.space.server_space:delete({ req.url_server_old, req.machine_name_old })
        box.space.server_space:insert({
            url_server,
            process,
            log_name,
            password,
            machine_name,
            mode
        })
        box.commit()
        return utils.responseRaw(nil)
    end
end

--- @param request {url_server: string, machine_name: string, log_name_server: string, password_server: string, process_name: string, mode_basic: string}
function ServerSpace.AddConfig(request)
    local req = request:json()
    local url_server = req.url_server
    local mode = req.mode_basic
    local machine_name = req.machine_name
    local log_name = req.log_name_server
    local password = req.password_server
    local process = req.process_name
    if url_server == nil or #url_server == 0 then
        return utils.responseError("empty url_server", 402)
    end
    if machine_name == nil or #machine_name == 0 then
        return utils.responseError("empty machine_name", 402)
    end
    if mode == nil then
        return utils.responseError("empty mode_basic", 402)
    end
    if mode == true then
        if log_name == nil or password == nil then
            return utils.responseError("empty log_name_server or password_server for mode_basic = true", 402)
        end
    else
        log_name = nil
        password = nil
    end
    if process == nil or #process == 0 then
        return utils.responseError("empty process_name", 402)
    end
    if box.space.processes:get { process } == nil then
        return utils.responseError("process not found", 404)
    end
    if box.space.server_space:get { url_server, machine_name } ~= nil then
        return utils.responseError("duplicate config", 402)
    end
    box.begin()
    box.space.server_space:insert({
        url_server,
        process,
        log_name,
        password,
        machine_name,
        mode
    })
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {url_server: string, machine_name: string}
function ServerSpace.GetConfig(request)
    local req = request:json()
    local out = {}
    local url_server = req.url_server
    if url_server == nil or #url_server == 0 then
        return utils.responseError("empty url_server", 402)
    end
    local machine_name = req.machine_name
    if machine_name == nil or #machine_name == 0 then
        return utils.responseError("empty machine_name", 402)
    end
    local config = box.space.server_space:get { url_server, machine_name }
    if config == nil or #config == 0 then
        return utils.responseError("config not found", 404)
    end
    table.insert(out, {
        url_server = config.url_server,
        process_name = config.process_name,
        log_name_server = config.log_name_server,
        password_server = config.password_server,
        machine_name = config.machine_name,
    })
    return utils.responseRaw(out)
end

return ServerSpace