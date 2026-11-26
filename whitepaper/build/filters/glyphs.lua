-- The default LaTeX font has no glyphs for a few symbols the paper uses.
-- For PDF output only, render them as LaTeX math symbols. HTML keeps them.

local map = {
  ["●"] = "$\\bullet$",
  ["→"] = "$\\rightarrow$",
}

function Str(el)
  if not FORMAT:match("latex") then return nil end
  local found = false
  for sym in pairs(map) do
    if el.text:find(sym, 1, true) then found = true end
  end
  if not found then return nil end

  local out = {}
  local buf = ""
  for _, cp in utf8.codes(el.text) do
    local ch = utf8.char(cp)
    if map[ch] then
      if buf ~= "" then out[#out + 1] = pandoc.Str(buf); buf = "" end
      out[#out + 1] = pandoc.RawInline("latex", map[ch])
    else
      buf = buf .. ch
    end
  end
  if buf ~= "" then out[#out + 1] = pandoc.Str(buf) end
  return out
end
