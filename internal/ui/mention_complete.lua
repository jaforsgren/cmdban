-- @mention completion for the cmdban comment buffer, sourced by cmdban when it
-- opens a comment in Neovim. Everything is scoped to this buffer, so the
-- user's own configuration is left alone. The people come from the JSON file
-- CMDBAN_MENTION_USERS names; without it the buffer edits as plain markdown.

local users_path = vim.env.CMDBAN_MENTION_USERS
if not users_path or vim.fn.filereadable(users_path) == 0 then
  return
end
local decoded, users = pcall(vim.json.decode, table.concat(vim.fn.readfile(users_path), "\n"))
if not decoded or type(users) ~= "table" or #users == 0 then
  return
end

local buf = vim.api.nvim_get_current_buf()

-- The first match is preselected so <CR> takes it. completeopt is global-local
-- from Neovim 0.11; older versions only take it globally, which still only
-- affects this cmdban editing session.
local completeopt = "menuone,noinsert"
if not pcall(function() vim.bo[buf].completeopt = completeopt end) then
  vim.o.completeopt = completeopt
end

-- mention_query returns where the @ under the cursor starts and what was typed
-- after it. An @ inside a word (an email address) or an already completed
-- @<name> is not a mention being typed.
local function mention_query()
  local col = vim.api.nvim_win_get_cursor(0)[2]
  local before = vim.api.nvim_get_current_line():sub(1, col)
  local at, query = before:match("()@([%w%._%-]*)$")
  if not at then
    return nil
  end
  if at > 1 and not before:sub(at - 1, at - 1):match("[%s%(%[%{\"'`]") then
    return nil
  end
  return at, query
end

local function matches(user, query)
  if query == "" then
    return true
  end
  query = query:lower()
  return (user.uniqueName or ""):lower():find(query, 1, true) ~= nil
    or (user.displayName or ""):lower():find(query, 1, true) ~= nil
end

local function complete_mention()
  local at, query = mention_query()
  if not at then
    return
  end
  local items = {}
  for _, user in ipairs(users) do
    if user.uniqueName and matches(user, query) then
      -- equal = 1 keeps Neovim from filtering the list again by prefix, so a
      -- match on the display name stays listed.
      table.insert(items, {
        word = "@<" .. user.uniqueName .. ">",
        abbr = user.displayName or user.uniqueName,
        menu = user.uniqueName,
        equal = 1,
      })
    end
  end
  vim.fn.complete(at, items)
end

local group = vim.api.nvim_create_augroup("CmdbanMentions", { clear = true })
vim.api.nvim_create_autocmd({ "TextChangedI", "TextChangedP" }, {
  group = group,
  buffer = buf,
  callback = complete_mention,
})

local function when_menu_open(menu_key, fallback)
  return function()
    if vim.fn.pumvisible() == 1 then
      return menu_key
    end
    return fallback
  end
end

local map_opts = { buffer = buf, expr = true, replace_keycodes = true }
vim.keymap.set("i", "<Tab>", when_menu_open("<C-n>", "<Tab>"), map_opts)
vim.keymap.set("i", "<S-Tab>", when_menu_open("<C-p>", "<S-Tab>"), map_opts)
vim.keymap.set("i", "<CR>", function()
  if vim.fn.pumvisible() == 1 and vim.fn.complete_info({ "selected" }).selected ~= -1 then
    return "<C-y>"
  end
  return "<CR>"
end, map_opts)
