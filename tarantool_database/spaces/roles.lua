local utils = require('utils.utils')
local log = require('log')
local Roles = {}

function Roles.new()
    local roles = box.schema.create_space('roles', { engine = 'vinyl', format = {
        { name = 'role_name', type = 'string', is_nullable = false },
    }, if_not_exists = true, field_count = 1, is_sync = true })

    roles:create_index('primary', {
        type = 'tree',
        parts = { 'role_name' },
        unique = true,
        if_not_exists = true
    })
end

function Roles.GetAllRoles()
    local out = {}
    for _, item in box.space.roles.index.primary:pairs({}, { full_scan = true }) do
        table.insert(out, {
            role = item.role
        })
    end
    return utils.responseRaw(out)
end

--- @param request {role: string}
function Roles.AddRole(request)
    local req = request:json()
    local role = req.role
    if box.space.roles.index.primary:get{role} ~= nil then
        return utils.responseError('Role already exists', 402)
    end

end

return Roles