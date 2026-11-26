-- Numbers every external source and builds a References section.
--
-- Each link to an external page (other than the project's own repository)
-- keeps its text and gets a bracketed number after it, for example
-- "configuration docs [3]". The same URL always gets the same number.
-- A "References" section listing every numbered URL is appended at the end.

local repo_prefix = "https://github.com/arnavmaiti/guardrail-interop/"
local numbers = {}
local order = {}

local function is_source(url)
  return url:match("^https?://") and url:sub(1, #repo_prefix) ~= repo_prefix
end

function Link(el)
  local url = el.target
  if not is_source(url) then return nil end
  -- Normalize so links that differ only by a trailing slash share a number.
  local key = url:gsub("/$", "")
  if not numbers[key] then
    order[#order + 1] = url
    numbers[key] = #order
  end
  local n = numbers[key]
  return { el, pandoc.Str("\u{00A0}[" .. n .. "]") }
end

function Pandoc(doc)
  if #order == 0 then return doc end
  local items = {}
  for i, url in ipairs(order) do
    items[#items + 1] = pandoc.Para({
      pandoc.Str("[" .. i .. "]"), pandoc.Space(),
      pandoc.Link(pandoc.Str(url), url),
    })
  end
  doc.blocks:insert(pandoc.Header(1, "References", pandoc.Attr("references", { "unnumbered" })))
  doc.blocks:insert(pandoc.Para({ pandoc.Str(
    "All sources were read on the dates given in the sections that cite them "
    .. "(2026-11-25 or 2026-11-26).") }))
  for _, item in ipairs(items) do doc.blocks:insert(item) end
  return doc
end

return {
  { Link = Link },
  { Pandoc = Pandoc },
}
