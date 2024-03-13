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
    if box.space.value_base_space:get { url_server, machine_name, process_name } ~= nil then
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
        unique = true,
        if_not_exists = true
    })
end

function createNewSpace(url_server, machine_name, process_name)
    local space_name = 'space_' .. url_server .. '_' .. machine_name .. '_' .. process_name
    local process = box.space.processes:select({ process_name })
    local nodes_types = process[1].nodes_names
    local nodes_names = process[1].browse_name_sub_node
    local mapping = {}
    local keys = {}
    --for _, key in pairs(nodes_names) do
    --    table.insert(keys, key)
    --end
    --for _, val in pairs(keys) do
    --    table.insert(mapping, { [val] = nodes_types[val] })
    --end
    for _, val in pairs(nodes_names) do
        table.insert(mapping, { [val] = nodes_types[val] })
    end
    local fields = {
        { name = 'log_id', type = 'integer', is_nullable = false },
        { name = 'dt', type = 'string', is_nullable = false },
        { name = 'dt_unix', type = 'integer', is_nullable = false }
    }
    for i = 1, #mapping do
        for j, val in pairs(mapping[i]) do
            if tostring(val) == "integer" or tostring(val) == "number" then
                table.insert(fields, {
                    name = tostring(j), type = tostring(val), is_nullable = true
                })
                table.insert(fields, {
                    name = (tostring(j) .. "_oracle"), type = "number", is_nullable = true
                })
            else
                table.insert(fields, {
                    name = tostring(j), type = tostring(val), is_nullable = true
                })
            end
        end
    end
    box.begin()
    log.info(space_name)
    log.info(fields)
    log.info(#fields)
    box.schema.create_space(space_name, { engine = 'vinyl', format = fields, if_not_exists = true, field_count = #fields, is_sync = true })
    box.commit()

    --createFunctionsForSpace(space_name, process_name)
end

function createFunctionsForSpace(space_name, process_name)
    _G[space_name .. '_import_data'] = function(data)
        local old_record = box.space[space_name].index.dt_unix_idx:get({ data.dt_unix })
        if old_record ~= nil then
            return
        end
        local insert_data = { box.NULL }
        local process = box.space.processes:get { process_name }
        local nodes_names = process.nodes_names
        local fields = { 'dt', 'dt_unix' }
        for val, _ in pairs(nodes_names) do
            table.insert(fields, val)
        end
        table.sort(fields)
        -- Поиск двух ближайших значений в базе данных по времени для расчета скользящей прямой
        local current_dt_unix = data['dt_unix']
        local prev_records = box.space[space_name].index.dt_unix_idx:select({ current_dt_unix }, { iterator = 'LE', limit = 60 })

        local speed_sum = {}
        local count = {}
        local true_fields = {}
        for key, val in pairs(nodes_names) do
            if val == "integer" or val == "number" then
                table.insert(true_fields, key)
            end
        end
        if #prev_records ~= 0 then
            for _, record in pairs(prev_records) do
                for _, field in pairs(true_fields) do
                    if speed_sum[field] == nil then
                        speed_sum[field] = 0
                    end
                    if count[field] == nil then
                        count[field] = 0
                    end
                    local distance = current_dt_unix - record.dt_unix
                    local weight = 1 / (1 + 0.0001 * distance)
                    speed_sum[field] = speed_sum[field] + weight * (data[field] - record[field])
                    count[field] = count[field] + weight
                end
            end
        end
        local current_value = {}
        if speed_sum[true_fields[1]] == nil then
            for _, field in ipairs(true_fields) do
                current_value[field] = false
            end
        else
            for key, val in pairs(speed_sum) do
                if count[key] == 0 then
                    current_value[key] = data[key]
                else
                    local average_speed = val / count[key]
                    current_value[key] = average_speed
                end
            end
        end
        for _, field in ipairs(fields) do
            if current_value[field] == false or current_value[field] ~= nil then
                table.insert(insert_data, data[field])
                if current_value[field] == false then
                    table.insert(insert_data, box.NULL)
                else
                    table.insert(insert_data, current_value[field])
                end
            else
                table.insert(insert_data, data[field])
            end
        end
        log.info(insert_data)
        box.space[space_name]:insert(insert_data)
    end
    --- @param request {date: string}

    server:route({ path = 'api/' .. "get_data_by_date_from" .. space_name, method = 'GET' }, function(request)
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