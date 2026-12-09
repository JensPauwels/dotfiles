return {
	"nvim-lualine/lualine.nvim",
	dependencies = { "nvim-tree/nvim-web-devicons" },
	event = "VeryLazy",
	opts = {
		options = {
			theme = "auto", -- picks lualine/themes/aura.lua from the colorscheme
			globalstatus = true,
			-- rounded ends on the mode and location pills, nothing in between
			section_separators = { left = "\u{e0b4}", right = "\u{e0b6}" },
			component_separators = "",
		},
		sections = {
			lualine_a = { { "mode", separator = { left = "\u{e0b6}", right = "\u{e0b4}" } } },
			lualine_b = {
				{ "branch", icon = "\u{e725}" },
				-- "#123 4/9" (viewed/changed files) while reviewing a pull request
				{
					function() return require("pulls.review").status() end,
					cond = function() return package.loaded["pulls.review"] ~= nil end,
				},
			},
			lualine_c = {
				{ "filetype", icon_only = true, padding = { left = 1, right = 0 } },
				{ "filename", path = 1, symbols = { modified = "●", readonly = "\u{f023}" } },
				{ "diff", symbols = { added = "+", modified = "~", removed = "-" } },
			},
			lualine_x = {
				{
					"diagnostics",
					symbols = { error = "\u{f057} ", warn = "\u{f071} ", info = "\u{f05a} ", hint = "\u{f0eb} " },
				},
				{ "lsp_status", icon = "", symbols = { done = "", separator = " " } },
			},
			lualine_y = { "progress" },
			lualine_z = { { "location", separator = { left = "\u{e0b6}", right = "\u{e0b4}" } } },
		},
	},
}
