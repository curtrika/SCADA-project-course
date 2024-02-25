local utils = require('utils.utils')
local json = require('json')
local Documentation = {}

function Documentation.new()
    local documentation = box.schema.create_space('documentation', { engine = 'vinyl', format = {
        { name = 'process_name', type = 'string', is_nullable = false },
        { name = 'url_on_S3', type = 'string', is_nullable = false },
    }, if_not_exists = true, field_count = 2, is_sync = true })

    documentation:create_index('primary', {
        type = 'tree',
        parts = { 'process_name' },
        if_not_exists = true
    })
end

function Documentation.GetAllDocs()
    local out = {}
    for _, item in box.space.documentation:pairs({}, { full_scan = true }) do
        table.insert(out, {
            process_name = item.process_name,
            url_on_S3 = item.url_on_S3,
        })
    end
    return utils.responseRaw(out)
end

--- @param request {process_name: string}
function Documentation.GetDoc(request)
    local req = request:json()
    local process_name = req.process_name
    if process_name == nil then
        return utils.responseError("process_name is required", 402)
    end
    local out = {}
    local documentation = box.space.documentation:get { process_name }
    table.insert(out, {
        process_name = documentation.process_name,
        url_on_S3 = documentation.url_on_S3})
    return utils.responseRaw(out)
end

--- @param request {user_log: string, user_role_id: number, user_pass: string, user_name: string}
function Documentation.AddUser(request)
    local req = request:json()
    if req.user_log == nil then
        return utils.responseError("Login is required", 402)
    end
    if req.user_role_id == nil then
        return utils.responseError("Role is required", 402)
    end
    if req.user_name == nil then
        return utils.responseError("Name is required", 402)
    end
    if req.user_pass == nil then
        return utils.responseError("Password is required", 402)
    end
    if box.space.users_space:get { req.user_log } ~= nil then
        return utils.responseError('Login already exists', 402)
    end
    box.begin()
    box.space.roles:insert { req.user_name, req.user_log, req.user_pass, req.user_role_id }
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {user_log: string}
function Documentation.DeleteRole(request)
    local req = request:json()
    local user_log = req.user_log
    if box.space.users_space:get { user_log } == nil then
        return utils.responseError('User not exists', 402)
    end
    box.begin()
    box.space.users_space:delete { user_log }
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {user_log_old: string, user_log: string, user_pass:string, user_role_id:string, user_name: string}
function Documentation.ChangeUser(request)
    local req = request:json()
    local old_tuple = box.space.users_space:get{req.user_log_old}
    if old_tuple == nil then
        return utils.responseError('User not exists', 402)
    end
    local user_name = req.user_name
    local user_pass = req.user_pass
    local user_role_id = req.user_role_id
    if user_name == nil then
        user_name = old_tuple.user_name
    end
    if user_pass == nil then
        user_pass = old_tuple.user_pass
    end
    if user_role_id == nil then
        user_role_id = old_tuple.user_role_id
    end
    if req.user_log == nil then
        box.begin()
        box.space.users_space:update({req.user_log_old}, {{'=', 1, req.user_name}, {'=', 3, req.user_pass}, {'=', 4, req.user_role_id}})
        box.commit()
        return utils.responseRaw(nil)
    end
    if box.space.users_space:get { req.user_log } ~= nil then
        return utils.responseError('Login already exists', 402)
    end
    box.begin()
    box.space.users_space:delete{req.user_log_old}
    box.space.users_space:insert{req.user_name, req.user_log, req.user_pass, req.user_role_id}
    box.commit()
    return utils.responseRaw(nil)
end

return Documentation