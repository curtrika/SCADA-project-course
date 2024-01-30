local utils = require('utils.utils')

local Processes = {}

function Processes.new()
    local configs = box.schema.create_space('processes', { engine = 'vinyl', format = {
        { name = 'process_name', type = 'string', is_nullable = false },
        { name = 'browse_name_main_node', type = 'array', is_nullable = false },
        { name = 'browse_name_sub_node', type = 'array', is_nullable = true },
        { name = 'nodes_names', type = 'array', is_nullable = true },
        { name = 'value_up_warning', type = 'array', is_nullable = false },
        { name = 'value_down_warning', type = 'array', is_nullable = false },
        { name = 'value_up_accident', type = 'array', is_nullable = false },
        { name = 'value_down_accident', type = 'array', is_nullable = false },
    }, if_not_exists = true, field_count = 8, is_sync = true })

    configs:create_index('primary', {
        type = 'tree',
        parts = { 'process_name' },
        unique = true,
        if_not_exists = true
    })
end

--function Processes.GetAllProcesses()
--    local out = {}
--    for _, item in box.space.processes.index.primary:pairs({}, { full_scan = true }) do
--        table.insert(out, {
--            process_name = item.process_name,
--            browse_name_main_node = item.browse_name_main_node,
--            browse_name_sub_node = item.browse_name_sub_node,
--            nodes_names = item.nodes_names,
--            value_up_warning = item.value_up_warning,
--            value_down_warning = item.value_down_warning,
--            value_up_accident = item.value_up_accident,
--            value_down_accident = item.value_down_accident
--        })
--    end
--    return utils.responseRaw(out)
--end
--
----- @param request {process_name: string, browse_name_main_node: string, browse_name_sub_node: string, nodes_names: string, value_up_warning: string, value_down_warning: string, value_up_accident: string, value_down_accident: string}
--function Processes.AddProcess(request)
--    local req = request:json()
--    local process_name = req.process_name
--    local browse_name_main_node = req.browse_name_main_node
--    local browse_name_sub_node = req.browse_name_sub_node
--    local nodes_names = req.nodes_names
--    local value_up_warning = req.value_up_warning
--    local value_down_warning = req.value_down_warning
--    local value_up_accident = req.value_up_accident
--    local value_down_accident = req.value_down_accident
--end

return Processes