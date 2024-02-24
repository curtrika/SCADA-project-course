local utils = require('utils.utils')
local json = require('json')
local Users_space = {}

function Users_space.new()
    local users_space = box.schema.create_space('users_space', { engine = 'vinyl', format = {
        { name = 'user_name', type = 'string', is_nullable = false },
        { name = 'user_log', type = 'string', is_nullable = false },
        { name = 'user_pass', type = 'string', is_nullable = false },
        { name = 'user_role_id', type = 'integer', is_nullable = false },
    }, if_not_exists = true, field_count = 4, is_sync = true })

    users_space:create_index('primary', {
        type = 'tree',
        parts = { 'user_log' },
        if_not_exists = true
    })
end

function Users_space.GetAllUsers()
    local out = {}
    for _, item in box.space.users_space:pairs({}, { full_scan = true }) do
        table.insert(out, {
            user_name = item.user_name,
            user_log = item.user_log,
            user_pass = item.user_pass,
            user_role_id = item.user_role_id })
    end
    return utils.responseRaw(out)
end

--- @param request {user_log: string}
function Users_space.GetUser(request)
    local req = request:json()
    local user_log = req.user_log
    if user_log == nil then
        return utils.responseError("process_name is required", 402)
    end
    local out = {}
    local user = box.space.users_space:select { req.user_log }
    table.insert(out, {
        user_name = user.user_name,
        user_log = user.user_log,
        user_pass = user.user_pass,
        user_role_id = user.user_role_id })
    return utils.responseRaw(out)
end

--- @param request {user_log: string, user_role_id: number, user_pass: string, user_name: string}
function Users_space.AddUser(request)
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
function Users_space.DeleteRole(request)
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
function Users_space.ChangeUser(request)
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

return Users_space