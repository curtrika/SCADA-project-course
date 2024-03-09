local utils = require('utils.utils')
local ValueBaseSpace = {}
log = require("log")

function ValueBaseSpace.new()
    local value_base_space = box.schema.create_space('value_base_space', { engine = 'vinyl', format = {
        { name = 'url_server', type = 'string', is_nullable = false },
        { name = 'machine_name', type = 'string', is_nullable = false },
        { name = 'process_name', type = 'string', is_nullable = false },
    }, if_not_exists = true, field_count = 3, is_sync = true })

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
    local url_server = tostring(req.url_server)
    local machine_name = tostring(req.machine_name)
    local process_name = tostring(req.process_name)
    if box.space.value_base_space:get{url_server, machine_name, process_name} ~=nil then
        return utils.responseError("Duplicate space", 402)
    end
    createNewSpace(url_server, machine_name, process_name)
    createIndexAndSeq(url_server, machine_name, process_name)
    box.space.value_base_space:insert { url_server, machine_name, process_name }
    return utils.responseRaw(nil)
end

--- @param request {url_server: string, machine_name: string, process_name: string}
function ValueBaseSpace.DeleteSpace(request)
    local req = request:json()
    local url_server = tostring(req.url_server)
    local machine_name = tostring(req.machine_name)
    local process_name = tostring(req.process_name)
    if box.space.value_base_space:get { url_server, machine_name, process_name } == nil then
        return utils.responseError('Space not exists', 402)
    end
    box.begin()
    box.space.value_base_space:delete { req.url_server, req.machine_name, req.process_name }
    deleteSpace(req.url_server, req.machine_name, req.process_name)
    box.commit()
    --function of creation of delete space
    return utils.responseRaw(nil)
end

function createIndexAndSeq(url_server, machine_name, process_name)
    local space_name = 'space_' .. url_server .. '_' .. machine_name .. '_' .. process_name
    box.schema.sequence.create(space_name .. '_seq', { if_not_exists = true })
    box.space[space_name]:create_index('primary', {
        type = 'tree',
        parts = { 'log_id' },
        sequence = space_name .. '_seq',
        if_not_exists = true
    })
    box.space[space_name]:create_index('dt_unix_idx', {
        type = 'tree',
        parts = { 'dt_unix' },
        unique = false,
        if_not_exists = true
    })
end

function createNewSpace(url_server, machine_name, process_name)
    log.info("space creation")
    local space_name = 'space_' .. url_server .. '_' .. machine_name .. '_' .. process_name
    local process = box.space.processes:get { process_name }
    local nodes_types = process.nodes_names
    local nodes_names = process.browse_nodes_names
    local mapping = {}
    log.info(url_server)
    for j, val in pairs(nodes_names) do
        table.insert(mapping, { [val] = nodes_types[val] })
    end
    local fields = {
        { name = 'log_id', type = 'integer', is_nullable = false },
        { name = 'dt', type = 'string', is_nullable = false },
        { name = 'dt_unix', type = 'integer', is_nullable = false }
    }
    for i = 1, #mapping do
        for j, val in pairs(mapping[i]) do
            table.insert(fields, {
                name = tostring(j), type = tostring(val), is_nullable = true
            })
        end
    end
    log.info("space prepera complited]")
    local new_space = box.schema.create_space(space_name, { engine = 'vinyl', format = fields, if_not_exists = true, field_count = #fields, is_sync = true })
    log.info("space creation complited]")

    createFunctionsForSpace(space_name, process_name)
end

function createFunctionsForSpace(space_name, process_name)
    _G[space_name .. '_import_data'] = function(data)
        local insert_data = {}
        local process = box.space.processes:get { process_name }
        local nodes_names = process.nodes_names
        local fields = {'dt', 'dt_unix'}
        log.info(data)
        for val, _ in pairs(nodes_names) do
            table.insert(fields, val)
        end
        log.info(fields)
        table.insert(insert_data, box.NULL)
        for _, field in ipairs(fields) do
            table.insert(insert_data, data[field])
        end
        log.info(insert_data)
        box.space[space_name]:insert(insert_data)
        log.info(utils.toRFC3339(os.time()))
    end
    --- @param request {date: string}
    server:route({ path = 'api/'.. "get_data_by_date_from" ..space_name, method = 'GET' }, function(request)
        local req = request:json()
        local unix = utils.toUnix(req.date)
        local finalTable = box.space[space_name].index.dt_unix_idx:select({ unix }, { iterator = 'GE' })
        if finalTable ~= nil and #finalTable > 0 then
            return utils.responseRaw(finalTable)
        end
        return utils.responseRaw(nil)
    end)
end

function deleteSpace(url_server, machine_name, process_name)
    local space_name = 'space_' .. url_server .. '_' .. machine_name .. '_' .. process_name
    box.space[space_name]:drop()
end

return ValueBaseSpace