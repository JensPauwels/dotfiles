-- The split you are in takes 70% of the screen; the others share the rest.
-- Moving to another split grows that one and shrinks the one you left.
-- Sidebars and panels (explorer, diff panels, terminals) keep their size.
-- A plugin can opt one of its windows in with `vim.w[win].focus_resize = true`
-- and read the ratio from `vim.g.focus_resize_ratio` (nil while switched off).
-- :FocusResize toggles it.
local RATIO = 0.7
local enabled = true
vim.g.focus_resize_ratio = RATIO

--- A normal editing window: not a float, not a panel, not fixed in size.
local function resizable(win)
	if vim.api.nvim_win_get_config(win).relative ~= "" then
		return false
	end
	if vim.wo[win].winfixwidth or vim.wo[win].winfixheight then
		return false
	end
	return vim.w[win].focus_resize == true or vim.bo[vim.api.nvim_win_get_buf(win)].buftype == ""
end

local function resize()
	local win = vim.api.nvim_get_current_win()
	if not enabled or not resizable(win) then
		return
	end
	-- Space the sidebars hold is not ours to hand out
	local width = vim.o.columns
	for _, w in ipairs(vim.api.nvim_tabpage_list_wins(0)) do
		if w ~= win and vim.wo[w].winfixwidth and vim.api.nvim_win_get_config(w).relative == "" then
			width = width - vim.api.nvim_win_get_width(w) - 1
		end
	end
	-- Only grows: a window that already has more (the only split) stays as is
	local want_w = math.floor(width * RATIO)
	if vim.api.nvim_win_get_width(win) < want_w then
		vim.api.nvim_win_resize(win, want_w, -1)
	end
	local want_h = math.floor((vim.o.lines - vim.o.cmdheight - 1) * RATIO)
	if vim.api.nvim_win_get_height(win) < want_h then
		vim.api.nvim_win_resize(win, -1, want_h)
	end
end

local group = vim.api.nvim_create_augroup("focus_resize", { clear = true })
vim.api.nvim_create_autocmd({ "WinEnter", "VimResized" }, {
	group = group,
	-- scheduled: a window that was just created has its buffer set afterwards
	callback = function() vim.schedule(resize) end,
})

vim.api.nvim_create_user_command("FocusResize", function()
	enabled = not enabled
	vim.g.focus_resize_ratio = enabled and RATIO or nil
	if enabled then
		resize()
	else
		vim.cmd.wincmd("=")
	end
	vim.notify("Focus resize " .. (enabled and "on" or "off"))
end, { desc = "Toggle: the active split takes 70% of the screen" })
