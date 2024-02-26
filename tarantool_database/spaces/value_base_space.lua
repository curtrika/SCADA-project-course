local utils = require('utils.utils')
local ValueBaseSpace = {}

function ValueBaseSpace.new()
    local value_base_space = box.schema.create_space('value_base_space', { engine = 'vinyl', format = {
        { name = 'url_server', type = 'string', is_nullable = false},
        { name = 'machine_name', type = 'string', is_nullable = false },
        { name = 'process_name', type = 'string', is_nullable = false },
    }, if_not_exists = true, field_count = 2, is_sync = true })

    value_base_space:create_index('primary', {
        type = 'tree',
        parts = { 'url_server', 'machine_name', 'process_name'},
        unique = true,
        if_not_exists = true
    })
end

--- @param request {url_server: string, machine_name: string, process_name: string}
function ValueBaseSpace.AddSpace(request)
    local req = request:json()
    box.begin()
    box.space.value_base_space:insert { req.url_server, req.machine_name, req.process_name }
    box.commit()
    --function of creation of space
    return utils.responseRaw(nil)
end

--- @param request {url_server: string, machine_name: string, process_name: string}
function ValueBaseSpace.DeleteSpace(request)
    local req = request:json()
    if box.space.value_base_space:get { req.url_server, req.machine_name, req.process_name } == nil then
        return utils.responseError('Space not exists', 402)
    end
    box.begin()
    box.space.value_base_space:delete { req.url_server, req.machine_name }
    box.commit()
    --function of creation of delete space
    return utils.responseRaw(nil)
end

--- @param request {url_server: string, machine_name: string, process_name: string}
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