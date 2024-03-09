local utils = require('utils.utils')
local Processes = {}

function Processes.new()
    local processes = box.schema.create_space('processes', { engine = 'vinyl', format = {
        { name = 'process_name', type = 'string', is_nullable = false },
        { name = 'browse_name_main_node', type = 'string', is_nullable = false },
        { name = 'browse_name_sub_node', type = 'map', is_nullable = true },
        { name = 'nodes_names', type = 'map', is_nullable = true },
        { name = 'value_up_warning', type = 'map', is_nullable = false },
        { name = 'value_down_warning', type = 'map', is_nullable = false },
        { name = 'value_up_accident', type = 'map', is_nullable = false },
        { name = 'value_down_accident', type = 'map', is_nullable = false },
    }, if_not_exists = true, field_count = 8, is_sync = true })

    processes:create_index('primary', {
        type = 'tree',
        parts = { 'process_name' },
        unique = true,
        if_not_exists = true
    })
end

function Processes.GetAllProcesses()
    local out = {}
    for _, item in box.space.processes.index.primary:pairs({}, { full_scan = true }) do
        table.insert(out, {
            process_name = item.process_name,
            browse_name_main_node = item.browse_name_main_node,
            browse_name_sub_node = item.browse_name_sub_node,
            nodes_names = item.nodes_names,
            value_up_warning = item.value_up_warning,
            value_down_warning = item.value_down_warning,
            value_up_accident = item.value_up_accident,
            value_down_accident = item.value_down_accident
        })
    end
    return utils.responseRaw(out)
end

function check_equal_keys(array1, array2, array3, array4, array5)
    local check_map = {}
    for i, _ in pairs(array1) do
        table.insert(check_map, {
            field_name = i
        })
    end
    for _, arr in ipairs({ array2, array3, array4, array5 }) do
        for i, _ in pairs(arr) do
            local flag = false
            for j = 1, #check_map do
                if check_map[j].field_name == i then
                    flag = true
                end
            end
            if not flag then
                return true
            end
        end
    end
    return false -- Если все массивы имеют одинаковые ключи, возвращаем true
end

function check_equal_sizes(array1, array2)
    local check_map = {}
    for _, val in pairs(array1) do
        table.insert(check_map, {
            field_name = val
        })
    end
    for i, _ in pairs(array2) do
        local flag = false
        for j = 1, #check_map do
            if check_map[j].field_name == i then
                flag = true
            end
        end
        if not flag then
            return true
        end
    end
    return false -- Если все массивы имеют одинаковые ключи, возвращаем true
end


function check_types(array)
    for _, val in pairs(array) do
        if val ~= 'number' and val~='integer' and val~='string' and val~='boolean' then
            return true
        end
    end
    return false
end

--- @param request {process_name: string, browse_name_main_node: string, browse_name_sub_node: table, nodes_names: table, value_up_warning: table, value_down_warning: table, value_up_accident: table, value_down_accident: table}
function Processes.AddProcess(request)
    local req = request:json()
    local process_name = req.process_name
    local browse_name_main_node = req.browse_name_main_node
    local browse_name_sub_node = req.browse_name_sub_node
    local nodes_names = req.nodes_names
    local value_up_warning = req.value_up_warning
    local value_down_warning = req.value_down_warning
    local value_up_accident = req.value_up_accident
    local value_down_accident = req.value_down_accident
    if process_name == nil then
        return utils.responseError("process_name is required", 402)
    end
    if box.space.processes:get { process_name } ~= nil then
        return utils.responseError("duplicate process_name", 402)
    end
    if browse_name_main_node == nil then
        return utils.responseError("browse_name_main_node is required", 402)
    end
    if browse_name_sub_node == nil then
        return utils.responseError("browse_name_sub_node is required", 402)
    end
    if nodes_names == nil then
        return utils.responseError("nodes_names is required", 402)
    end
    if value_up_accident == nil or value_down_accident == nil or value_up_warning == nil or value_down_warning == nil then
        return utils.responseError("value_up_accident or value_down_accident or value_up_warning or value_down_warning is required", 402)
    end
    if check_equal_keys(value_up_accident, value_down_warning, value_up_warning, value_down_accident, nodes_names) then
        return utils.responseError("value_up_warning, value_down_warning, value_up_accident, value_down_accident and nodes_names must have the same size and keys", 402)
    end
    if check_equal_sizes(browse_name_sub_node, nodes_names) then
        return utils.responseError("browse_name_sub_node and nodes_names must have the same size", 402)
    end
    if check_types(nodes_names) then
        return utils.responseError("nodes_names types must be a number, integer, boolean or string", 402)
    end
    box.begin()
    box.space.processes:insert({
        process_name,
        browse_name_main_node,
        browse_name_sub_node,
        nodes_names,
        value_up_warning,
        value_down_warning,
        value_up_accident,
        value_down_accident
    })
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {process_name: string, browse_name_main_node: string, browse_name_sub_node: string, nodes_names: table, value_up_warning: table, value_down_warning: table, value_up_accident: table, value_down_accident: table}
function Processes.ChangeProcess(request)
    local req = request:json()
    local process_name = req.process_name
    local browse_name_main_node = req.browse_name_main_node
    local browse_name_sub_node = req.browse_name_sub_node
    local nodes_names = req.nodes_names
    local value_up_warning = req.value_up_warning
    local value_down_warning = req.value_down_warning
    local value_up_accident = req.value_up_accident
    local value_down_accident = req.value_down_accident
    if process_name == nil then
        return utils.responseError("process_name is required", 402)
    end
    local old_record = box.space.processes:get { process_name }
    if old_record == nil then
        return utils.responseError("not exist process_name", 402)
    end
    if #box.space.server_space.index.process_name_idx:select(process_name)~=0 then
        return utils.responseError("Exist configs with this process name. Delete them firstly", 402)
    end
    if browse_name_main_node == nil then
        browse_name_main_node = old_record.browse_name_main_node
    end
    if browse_name_sub_node == nil then
        browse_name_sub_node = old_record.browse_name_sub_node
    end
    if nodes_names == nil then
        nodes_names = old_record.nodes_names
    end
    if value_up_accident == nil then
        value_up_accident = old_record.value_up_accident
    end
    if value_down_accident == nil then
        value_down_accident = old_record.value_down_accident
    end
    if value_up_warning == nil then
        value_up_warning = old_record.value_up_warning
    end
    if value_down_warning == nil then
        value_down_warning = old_record.value_down_warning
    end
    if check_equal_keys(value_up_accident, value_down_warning, value_up_warning, value_down_accident, nodes_names) then
        return utils.responseError("value_up_warning, value_down_warning, value_up_accident, value_down_accident, browse_name_sub_node and nodes_names must have the same size", 402)
    end
    if check_equal_sizes(browse_name_sub_node, nodes_names) then
        return utils.responseError("browse_name_sub_node and nodes_names must have the same size", 402)
    end
    box.begin()
    box.space.processes:update({
        process_name
    }, { { '=', 2, browse_name_main_node },
         { '=', 3, browse_name_sub_node },
         { '=', 4, nodes_names },
         { '=', 5, value_up_warning },
         { '=', 6, value_down_warning },
         { '=', 7, value_up_accident },
         { '=', 8, value_down_accident } })
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {process_name: string}
function Processes.DeleteProcess(request)
    local req = request:json()
    local process_name = req.process_name
    if process_name == nil then
        return utils.responseError("process_name is required", 402)
    end
    if #box.space.server_space.index.process_name_idx:select { process_name } ~= 0 then
        return utils.responseError("process_name is in use, first delete all configs with this process_name", 402)
    end
    box.begin()
    box.space.processes:delete { process_name }
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request {process_name: string}
function Processes.GetProcess(request)
    local req = request:json()
    local out = {}
    local process_name = req.process_name
    if process_name == nil then
        return utils.responseError("process_name is required", 402)
    end
    local process = box.space.processes:get { process_name }
    if process == nil then
        return utils.responseError("not exist process_name", 402)
    end
    table.insert(out, {
        process_name = process.process_name,
        browse_name_main_node = process.browse_name_main_node,
        browse_name_sub_node = process.browse_name_sub_node,
        nodes_names = process.nodes_names,
        value_up_warning = process.value_up_warning,
        value_down_warning = process.value_down_warning,
        value_up_accident = process.value_up_accident,
        value_down_accident = process.value_down_accident,
    })
    return utils.responseRaw(out)
end
return Processes