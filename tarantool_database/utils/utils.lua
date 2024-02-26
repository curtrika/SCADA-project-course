local json = require('json')
local datetime = require('datetime')

local function makeResponseRaw(elem)
    if elem == nil then
        return {
            status = 204
        }
    end
    return {
        status = 200,
        headers = { ['Content-Type'] = 'application/json' },
        body = json.encode(elem)
    }
end

local function makeResponse(elem)
    if elem == nil then
        return {
            status = 204
        }
    end
    return makeResponseRaw({ data = elem })
end

local function makeErrorResponse(err, httpCode)
    local errs = {}
    table.insert(errs, err)
    return {
        status = httpCode,
        headers = { ['Content-Type'] = 'application/json' },
        body = json.encode({ errors = errs })
    }
end

local function toRFC3339(dtUnix)
    local dt = datetime.new {
        timestamp = dtUnix,
        --tz = 'Europe/Moscow'
    }
    local iv = datetime.interval.new { hour = 3 }
    dt:add(iv)
    return dt:format('%FT%T+03:00')
end

local function NowUnix()
    return os.time()
end

local function toRFC3339WithoutTZ(dtUnix)
    local dt = datetime.new {
        timestamp = dtUnix,
        --tz = 'Europe/Moscow'
    }
    local iv = datetime.interval.new { hour = 3 }
    dt:add(iv)
    return dt:format('%FT%T')
end

local function split (inputstr, sep)
    if sep == nil then
        sep = "%s"
    end
    local t = {}
    for str in string.gmatch(inputstr, "([^" .. sep .. "]+)") do
        table.insert(t, str)
    end
    return t
end

local function dateToUnix(dateSting)
    dtParse = split(dateSting, "-")
    local dt = datetime.new {
        year = tonumber(dtParse[1]),
        month = tonumber(dtParse[2]),
        day = tonumber(dtParse[3]),
        tzoffset = 180
    }
    return dt.timestamp
end

local function toDataFormat(dtUnix)
    local dt = datetime.new {
        timestamp = dtUnix,
        --tz = 'Europe/Moscow'
    }
    local iv = datetime.interval.new { hour = 3 }
    dt:add(iv)
    return dt:format('%Y-%m-%d')
end

local function convert_datetime_to_unix(dt_string)
    local pattern = "(%d+)-(%d+)-(%d+) (%d+):(%d+):(%d+)"
    local year, month, day, hour, min, sec = dt_string:match(pattern)
    local dt_table = {
        year = tonumber(year),
        month = tonumber(month),
        day = tonumber(day),
        hour = tonumber(hour),
        min = tonumber(min),
        sec = tonumber(sec)
    }
    return os.time(dt_table)
end

return {
    response = makeResponse,
    responseRaw = makeResponseRaw,
    responseError = makeErrorResponse,
    toRFC3339 = toRFC3339,
    toDataFormat = toDataFormat,
    dateToUnix = dateToUnix,
    toRFC3339WithoutTZ = toRFC3339WithoutTZ,
    NowUnix = NowUnix,
    toUnix = convert_datetime_to_unix
}