local utils = require('utils.utils')
local json = require('json')
local Documentation = {}

function Documentation.new()
    local documentation = box.schema.create_space('documentation', { engine = 'vinyl', format = {
        { name = 'doc_name', type = 'string', is_nullable = false },
        { name = 'author', type = 'string', is_nullable = true },
        { name = 'subject', type = 'string', is_nullable = true },
        { name = 'description', type = 'string', is_nullable = true },
        { name = 'publisher', type = 'string', is_nullable = true },
        { name = 'language', type = 'string', is_nullable = true },
        { name = 'dt_write', type = 'string', is_nullable = true },
        { name = 'dt_add', type = 'string', is_nullable = true },
        { name = 'type', type = 'string', is_nullable = true },
        { name = 'url_on_S3', type = 'string', is_nullable = true },
    }, if_not_exists = true, field_count = 10, is_sync = true })

    documentation:create_index('primary', {
        type = 'tree',
        parts = { 'doc_name' },
        if_not_exists = true
    })
    documentation:create_index('author_idx', {
        type = 'tree',
        parts = { 'author' },
        if_not_exists = true,
        unique = false
    })
    documentation:create_index('subject_idx', {
        type = 'tree',
        parts = { 'subject' },
        if_not_exists = true,
        unique = false
    })
    documentation:create_index('description_idx', {
        type = 'tree',
        parts = { 'description' },
        if_not_exists = true,
        unique = false
    })
    documentation:create_index('publisher_idx', {
        type = 'tree',
        parts = { 'publisher' },
        if_not_exists = true,
        unique = false
    })
    documentation:create_index('language_idx', {
        type = 'tree',
        parts = { 'language' },
        if_not_exists = true,
        unique = false
    })
    documentation:create_index('dt_write_idx', {
        type = 'tree',
        parts = { 'dt_write' },
        if_not_exists = true,
        unique = false
    })
    documentation:create_index('dt_add_idx', {
        type = 'tree',
        parts = { 'dt_add' },
        if_not_exists = true,
        unique = false
    })
    documentation:create_index('type_idx', {
        type = 'tree',
        parts = { 'type' },
        if_not_exists = true,
        unique = false
    })
end

function Documentation.GetAllDocs()
    local out = {}
    for _, item in box.space.documentation:pairs({}, { full_scan = true }) do
        table.insert(out, {
            doc_name = item.doc_name,
            url_on_S3 = item.url_on_S3,
            author = item.author,
            subject = item.subject,
            description = item.description,
            publisher = item.publisher,
            language = item.language,
            dt_write = item.dt_write,
            dt_add = item.dt_add,
            type = item.type,
        })
    end
    return utils.responseRaw(out)
end

--- @param request {doc_name: string}
function Documentation.GetDoc(request)
    local req = request:json()
    local out = {}
    local documentation = box.space.documentation:get { doc_name }
    table.insert(out, {
        doc_name = documentation.doc_name,
        url_on_S3 = documentation.url_on_S3})
    return utils.responseRaw(out)
end


function Documentation.GetDocV2(request)
    local req = request:json()
    local out = {}

    -- Проверяем наличие обязательного параметра doc_name в каждом элементе запроса
    for _, item in ipairs(req) do
        if item.doc_name == nil then
            return utils.responseError("doc_name is required", 402)
        end
    end

    -- Обработка запросов с различными критериями
    for _, item in ipairs(req) do
        local documentation = box.space.documentation:get { item.doc_name }
        if documentation then
            -- Создаем таблицу с данными документа
            local doc_data = {
                doc_name = documentation.doc_name,
                author = documentation.author,
                subject = documentation.subject,
                description = documentation.description,
                publisher = documentation.publisher,
                language = documentation.language,
                dt_write = documentation.dt_write,
                dt_add = documentation.dt_add,
                type = documentation.type,
                url_on_S3 = documentation.url_on_S3
            }
            table.insert(out, doc_data)
        else
            -- Документ с указанным именем не найден
            table.insert(out, { error = "Document not found for doc_name: " .. item.doc_name })
        end
    end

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
function Documentation.DeleteDoc(request)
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
function Documentation.ChangeDoc(request)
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