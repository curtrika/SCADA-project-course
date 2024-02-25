local utils = require('utils.utils')
local ValueBaseSpace = {}

function ValueBaseSpace.new()
    local value_base_space = box.schema.create_space('value_base_space', { engine = 'vinyl', format = {
        { name = 'role_id', type = 'integer', is_nullable = false},
        { name = 'role_name', type = 'string', is_nullable = false },
    }, if_not_exists = true, field_count = 2, is_sync = true })
    box.schema.sequence.create('roles_seq', {
        if_not_exists = true,
        min = 1,
        start = 1,
        cache = 0
    })

    value_base_space:create_index('primary', {
        type = 'tree',
        parts = { 'role_id' },
        sequence = 'roles_seq',
        if_not_exists = true
    })

    value_base_space:create_index('role_name_idx', {
        type = 'tree',
        parts = { 'role_name' },
        unique = true,
        if_not_exists = true
    })
end

function ValueBaseSpace.GetAllRoles()
    local out = {}
    for _, item in box.space.roles:pairs({}, { full_scan = true }) do
        table.insert(out, {
            role_name = item.role_name
        })
    end
    return utils.responseRaw(out)
end

--- @param request {role: string}
function ValueBaseSpace.AddRole(request)
    local req = request:json()
    local role = req.role
    if box.space.roles.index.role_name_idx:get { role } ~= nil then
        return utils.responseError('Role already exists', 402)
    end
    box.begin()
    box.space.roles:insert { nil, role }
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {role: string}
function ValueBaseSpace.DeleteRole(request)
    local req = request:json()
    local role = req.role
    if box.space.roles.index.role_name_idx:get { role } == nil then
        return utils.responseError('Role not exists', 402)
    end
    box.begin()
    box.space.roles.index.role_name_idx:delete { role }
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {role_old: string, role:string}
function ValueBaseSpace.ChangeRole(request)
    local req = request:json()
    local role = req.role
    local role_old = req.role_old
    if box.space.roles.index.role_name_idx:get { role_old } == nil then
        return utils.responseError('Role not exists', 402)
    end
    if box.space.roles.index.role_name_idx:get { role } ~= nil then
        return utils.responseError('Role already exists', 402)
    end
    box.begin()
    box.space.roles.index.role_name_idx:update(role_old, {{'=',2,role}})
    box.commit()
    return utils.responseRaw(nil)
end

return Roles