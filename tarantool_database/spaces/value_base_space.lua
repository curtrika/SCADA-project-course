local utils = require('utils.utils')
local ValueBaseSpace = {}

function ValueBaseSpace.new()
    local value_base_space = box.schema.create_space('value_base_space', { engine = 'vinyl', format = {
        { name = 'url_server', type = 'string', is_nullable = false },
        { name = 'machine_name', type = 'string', is_nullable = false },
        { name = 'process_name', type = 'string', is_nullable = false },
    }, if_not_exists = true, field_count = 2, is_sync = true })

    value_base_space:create_index('primary', {
        type = 'tree',
        parts = { 'url_server', 'machine_name', 'process_name' },
        unique = true,
        if_not_exists = true
    })
end

--- @param request {url_server: string, machine_name: string, process_name: string}
function ValueBaseSpace.AddSpace(request)
    local req = request:json()
    box.begin()
    box.space.value_base_space:insert { req.url_server, req.machine_name, req.process_name }
    createNewSpace(req.url_server, req.machine_name, req.process_name)
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {url_server: string, machine_name: string, process_name: string}
function ValueBaseSpace.DeleteSpace(request)
    local req = request:json()
    if box.space.value_base_space:get { req.url_server, req.machine_name, req.process_name } == nil then
        return utils.responseError('Space not exists', 402)
    end
    box.begin()
    box.space.value_base_space:delete { req.url_server, req.machine_name, req.process_name }
    deleteSpace(req.url_server, req.machine_name, req.process_name)
    box.commit()
    --function of creation of delete space
    return utils.responseRaw(nil)
end

function createNewSpace(url_server, machine_name, process_name)
    space_name = 'space_' .. url_server .. '_' .. machine_name .. '_' .. process_name
    local process = box.space.processes:get { process_name }
    local nodes_types = process.nodes_names
    local nodes_names = process.browse_name_sub_node
    local mapping = {}
    for _, val in pairs(nodes_names) do
        table.insert(mapping, { [val] = nodes_types[val] })
    end
    local fields = { { name = 'log_id', type = 'integer', is_nullable = false }, { name = 'dt', type = 'string', is_nullable = false }, { name = 'dt_unix', type = 'integer', is_nullable = false } }
    for i = 1, #mapping do
        for j, val in pairs(mapping[i]) do
            table.insert(fields, {
                name = tostring(j), type = tostring(val), is_nullable = true
            })
        end
    end
    new_space = box.schema.create_space(space_name, { engine = 'vinyl', format = fields, if_not_exists = true, field_count = #fields, is_sync = true })
    box.schema.sequence.create(space_name .. '_seq', { if_not_exists = true })
    new_space:create_index('primary', {
        type = 'tree',
        parts = { 'log_id' },
        sequence = space_name .. '_seq',
        if_not_exists = true
    })
    new_space:create_index('dt_unix_idx', {
        type = 'tree',
        parts = { 'dt_unix' },
        unique = false,
        if_not_exists = true
    })
end

function deleteSpace(url_server, machine_name, process_name)
    local space_name = 'space_' .. url_server .. '_' .. machine_name .. '_' .. process_name
    box.space._space.index.name:delete{space_name}
end

return ValueBaseSpace