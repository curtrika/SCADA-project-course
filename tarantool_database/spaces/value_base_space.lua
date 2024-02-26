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

function createNewSpace(url_server, machine_name, process_name)
    space_name = 'space' .. url_server .. '_'.. machine_name .. '_' .. process_name
    local process = box.space.processes:get{process_name}
    local nodes_types = process.nodes_names
    local nodes_names = process.browse_name_sub_node
    local mapping = {}
    for _, val in pairs(nodes_names) do
        table.insert(mapping, {{[val] = nodes_types[val]}})
    end
    local fields = {}
    for i = 1, #mapping do
        for i, val in pairs(mapping) do
        table.insert(fields, {
            name = tostring(i) , type = 'integer', is_nullable = false
        })
    end
    new_space = box.schema.create_space(space_name, { engine = 'vinyl', format = {
        { name = 'sequence', type = 'integer', is_nullable = false },
        { name = 'guid', type = 'string', is_nullable = false },
        { name = 'host_name', type = 'map', is_nullable = true },
        { name = 'approved', type = 'boolean', is_nullable = false },
        { name = 'dt', type = 'number', is_nullable = false },
    }, if_not_exists = true, field_count = 5, is_sync = true })
end


return Roles