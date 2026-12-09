return {
	"folke/snacks.nvim",
	priority = 1000,
	lazy = false,
	---@type snacks.Config
	opts = {
		picker = {
			sources = {
				files = {
					hidden = true,
					ignored = true,
					exclude = { "node_modules", ".git", "dist", ".terraform", "vendor", "coverage", ".next", "build" },
				},
				-- Go tests sit next to their file; hidden until T shows them.
				explorer = {
					exclude = { "*_test.go" },
					actions = {
						toggle_tests = function(picker)
							local hidden = vim.tbl_contains(picker.opts.exclude, "*_test.go")
							picker.opts.exclude = hidden and {} or { "*_test.go" }
							picker.list:set_target()
							picker:find()
						end,
					},
					win = { list = { keys = { ["T"] = "toggle_tests" } } },
				},
			},
		},
		bigfile = { enabled = true },
		explorer = { enabled = true },
		terminal = { enabled = true },
		rename = { enabled = true },
		notifier = { enabled = true, history = true },
		quickfile = { enabled = true },
		statuscolumn = { enabled = true },
		-- thin indent guides, the current scope a shade brighter; no animation
		indent = { enabled = true, animate = { enabled = false }, scope = { enabled = true } },
		words = { enabled = true },
		input = { enabled = true },
		image = { enabled = false },
	},
	keys = {
		{ "<C-t>", function() Snacks.terminal.toggle() end, desc = "Terminal: toggle", mode = { "n", "t" } },
		{
			"<leader>n",
			function()
				-- While reviewing a pull request (:PR review), the sidebar lists
				-- its changed files instead of the whole tree.
				if not require("pulls.review").tree() then
					Snacks.explorer()
				end
			end,
			desc = "Explorer: files (changed files while reviewing a PR)",
		},
		{ "<leader>N", function() Snacks.explorer() end, desc = "Explorer: always the full tree" },
		{ "<leader>s", function() Snacks.explorer.reveal() end, desc = "Explorer: reveal the current file" },
	},
}
