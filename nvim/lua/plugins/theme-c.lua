-- Local colorscheme: Aura Soft Dark, the same palette as Ghostty and Zed.
-- Source in nvim/local/aura.nvim (colours in lua/aura/palette.lua).
local here = vim.uv.fs_realpath(debug.getinfo(1, "S").source:sub(2)) or debug.getinfo(1, "S").source:sub(2)
local plugin_dir = vim.fn.fnamemodify(here, ":h:h:h") .. "/local/aura.nvim"

return {
	dir = plugin_dir,
	name = "aura.nvim",
	lazy = false,
	priority = 1000,
	config = function()
		vim.cmd.colorscheme("aura")
	end,
}
