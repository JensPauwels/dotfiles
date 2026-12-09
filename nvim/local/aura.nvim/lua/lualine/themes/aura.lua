-- Status line colours; lualine's `theme = "auto"` finds this by colorscheme name.
local p = require("aura.palette")

local function mode(color)
	return {
		a = { fg = p.bg_dark, bg = color, gui = "bold" },
		b = { fg = p.fg, bg = p.surface },
		c = { fg = p.fg_dim, bg = p.bg_dark },
	}
end

return {
	normal = mode(p.accent),
	insert = mode(p.green),
	visual = mode(p.pink),
	replace = mode(p.red),
	command = mode(p.orange),
	terminal = mode(p.blue),
	inactive = {
		a = { fg = p.gray, bg = p.bg_dark },
		b = { fg = p.gray, bg = p.bg_dark },
		c = { fg = p.gray, bg = p.bg_dark },
	},
}
