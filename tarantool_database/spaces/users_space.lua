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

--- @param request {user_log: string}
function Users_space.AddRole(request)
    local req = request:json()
    local user_log = req.user_log
    if user_log == nil then
        return utils.responseError("Login is required", 402)
    end
    if box.space.roles.index.role_name_idx:get { user_log } ~= nil then
        return utils.responseError('Login already exists', 402)
    end

    box.space.roles:insert { nil, role }
    return utils.responseRaw(nil)
end

----- @param request {role: string}
--function Users.DeleteRole(request)
--    local req = request:json()
--    local role = req.role
--    if box.space.roles.index.role_name_idx:get { role } == nil then
--        return utils.responseError('Role not exists', 402)
--    end
--    box.space.roles.index.role_name_idx:delete { role }
--    return utils.responseRaw(nil)
--end
--
----- @param request {role_old: string, role:string}
--function Users.ChangeRole(request)
--    local req = request:json()
--    local role = req.role
--    local role_old = req.role_old
--    if box.space.roles.index.role_name_idx:get { role_old } == nil then
--        return utils.responseError('Role not exists', 402)
--    end
--    if box.space.roles.index.role_name_idx:get { role } ~= nil then
--        return utils.responseError('Role already exists', 402)
--    end
--    box.space.roles.index.role_name_idx:update(role_old, { { '=', 2, role } })
--    return utils.responseRaw(nil)
--end

return Users_space