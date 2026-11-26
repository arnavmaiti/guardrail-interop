-- Rewrites repository-relative links (for example ../survey/3.1-x.md) into
-- absolute GitHub URLs, so they still work in the PDF and HTML, where the
-- original folder structure is gone. Internal anchors (#...) are kept.

local base = "https://github.com/arnavmaiti/guardrail-interop/blob/main/"

-- Files that live in whitepaper/experiments/ and are linked by bare name.
local experiments = {
  ["cmd"] = true, ["litellm"] = true, ["results"] = true,
  ["docker-compose.yml"] = true, ["Dockerfile"] = true, ["README.md"] = true,
}

local function resolve(path)
  -- Drop leading ./ and ../ segments; every link in the paper points inside
  -- the repository.
  path = path:gsub("^%./", "")
  while path:match("^%.%./") do path = path:gsub("^%.%./", "") end

  local first = path:match("^([^/]+)")
  if first == "docs" or first == "whitepaper" or first == "proposals" then
    return path
  elseif first == "survey" or first == "experiments" or first == "sections" then
    return "whitepaper/" .. path
  elseif path == "sources.md" or path == "outline.md" then
    return "whitepaper/" .. path
  elseif path:match("^3%.%d") then
    return "whitepaper/survey/" .. path
  elseif experiments[first] then
    return "whitepaper/experiments/" .. path
  end
  return "whitepaper/" .. path
end

function Meta(meta)
  if meta["repo-base"] then base = pandoc.utils.stringify(meta["repo-base"]) end
end

function Link(el)
  local t = el.target
  if t:match("^%a[%w+.-]*:") or t:match("^#") or t == "" then
    return nil -- absolute URL, mailto, or internal anchor
  end
  local path, anchor = t:match("^([^#]*)(#?.*)$")
  local resolved = resolve(path)
  -- Directory links go to the tree view, files to the blob view.
  if resolved:match("/$") then
    el.target = base:gsub("/blob/", "/tree/") .. resolved .. anchor
  else
    el.target = base .. resolved .. anchor
  end
  return el
end

return {
  { Meta = Meta },
  { Link = Link },
}
