local utils = require('utils.utils')
local json = require('json')
local Documentation = {}

function Documentation.new()
    local documentation = box.schema.create_space('documentation', { engine = 'vinyl', format = {
        { name = 'doc_name', type = 'string', is_nullable = false },
        { name = 'url_on_S3', type = 'string', is_nullable = false },
    }, if_not_exists = true, field_count = 2, is_sync = true })

    documentation:create_index('primary', {
        type = 'tree',
        parts = { 'doc_name' },
        if_not_exists = true
    })
end

function Documentation.GetAllDocs()
    local out = {}
    for _, item in box.space.documentation:pairs({}, { full_scan = true }) do
        table.insert(out, {
            doc_name = item.doc_name,
            url_on_S3 = item.url_on_S3,
        })
    end
    return utils.responseRaw(out)
end

--- @param request {doc_name: string}
function Documentation.GetDoc(request)
    local req = request:json()
    local doc_name = req.doc_name
    if doc_name == nil then
        return utils.responseError("doc_name is required", 402)
    end
    local out = {}
    local documentation = box.space.documentation:get { doc_name }
    table.insert(out, {
        doc_name = documentation.doc_name,
        url_on_S3 = documentation.url_on_S3})
    return utils.responseRaw(out)
end

--- @param request { url_on_S3: string, doc_name: string }
function Documentation.AddDoc(request)
    local req = request:json()
    if req.doc_name == nil then
        return utils.responseError("Login is required", 402)
    end
    if req.url_on_S3 == nil then
        return utils.responseError("Role is required", 402)
    end
    if box.space.documentation:get { req.doc_name } ~= nil then
        return utils.responseError('Doc already exists', 402)
    end
    if box.space.processes.get { req.doc_name } ~= nil then
        return utils.responseError('Process did not exist', 402)
    end
    box.begin()
    box.space.roles:insert { req.doc_name, req.url_on_S3 }
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request { doc_name: string }
function Documentation.DeleteRole(request)
    local req = request:json()
    local doc_name = req.doc_name
    if box.space.documentation:get { doc_name } == nil then
        return utils.responseError('User not exists', 402)
    end
    box.begin()
    box.space.documentation:delete { doc_name }
    box.commit()
    return utils.responseRaw(nil)
end

--- @param request { url_on_S3: string, doc_name: string }
function Documentation.ChangeUser(request)
    local req = request:json()
    if req.url_on_S3 == nil then
        return utils.responseError("new url_on_S3 is required", 402)
    end
    if req.doc_name == nil then
        return utils.responseError("doc_name is required", 402)
    end
    box.begin()
    box.space.documentation:update({req.doc_name}, {{'=', 2, req.url_on_S3}})
    box.commit()
    return utils.responseRaw(nil)
end

return Documentation