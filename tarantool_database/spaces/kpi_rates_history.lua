local utils = require('utils.utils')
local http = require('http.server')
local KpiRateHistory = {}
-- tarantoolctl connect tarantoolAdmin:123@localhost:3303
function KpiRateHistory.new()
    local kpiRateHistory = box.schema.create_space('kpi_rate_history_v2', { engine = 'vinyl', format = {
        { name = 'wh_id', type = 'integer', is_nullable = false },
        { name = 'prodtype_code', type = 'string', is_nullable = false },
        { name = 'dt', type = 'integer', is_nullable = false },
        { name = 'rate', type = 'number', is_nullable = false },
        { name = 'price_percent', type = 'number', is_nullable = true },
        { name = 'ch_employee_id', type = 'integer', is_nullable = false },
        { name = 'start_dt', type = 'integer', is_nullable = false },
    }, if_not_exists = true, field_count = 7, is_sync = true })


    kpiRateHistory:create_index('primary', {
        type = 'tree',
        parts = { 'wh_id', 'prodtype_code', 'dt' },
        unique = true,
        if_not_exists = true
    })
    local functionName = "ping_v2"
    server:route({ path = 'api/'.. functionName, method = 'GET' }, function()
        return utils.responseRaw(1+1)
    end)
    local res = {}
    res.status = 200
    res.headers = { ['Content-Type'] = 'text/plain' }
    res.body = 'Hello, world!'
    return res
end

return KpiRateHistory


local queue_new_space = box.schema.create_space(space_name, { engine = 'vinyl', format = {
    { name = 'sequence', type = 'integer', is_nullable = false },
    { name = 'guid', type = 'string', is_nullable = false },
    { name = 'host_name', type = 'map', is_nullable = true },
    { name = 'approved', type = 'boolean', is_nullable = false },
    { name = 'dt', type = 'number', is_nullable = false },
}, if_not_exists = true, field_count = 5, is_sync = true })

queue_new_space:create_index('primary', {
    type = 'tree',
    parts = { 'sequence' },
    unique = true,
    if_not_exists = true,
})