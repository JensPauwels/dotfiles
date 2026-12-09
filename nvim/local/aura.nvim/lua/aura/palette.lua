-- Aura's palette on a blue-slate background (#1c212c, the same as Ghostty),
-- with Aura's purple swapped for an orange accent. The background shades are
-- steps up and down from the background.
local M = {
	bg = "#1c212c",
	bg_dark = "#171b24", -- floats, menus, status line
	bg_hl = "#232936", -- cursor line
	surface = "#2f3646", -- borders, guides, inactive pills
	sel = "#38415a", -- visual selection
	line_nr = "#4d566b",
	gray = "#6d6d6d", -- comments
	fg = "#edecee",
	fg_dim = "#b4b2c0",

	accent = "#ff9e64", -- where Aura has purple
	orange = "#ffca85", -- amber, paler than the accent
	green = "#61ffca",
	pink = "#f694ff",
	blue = "#82e2ff",
	red = "#ff6767",
}

--- Mix `fg` over `bg`; `alpha` is how much of `fg` shows (0..1).
function M.blend(fg, bg, alpha)
	local function rgb(hex)
		return tonumber(hex:sub(2, 3), 16), tonumber(hex:sub(4, 5), 16), tonumber(hex:sub(6, 7), 16)
	end
	local fr, fg_, fb = rgb(fg)
	local br, bg_, bb = rgb(bg)
	local function mix(a, b)
		return math.floor(a * alpha + b * (1 - alpha) + 0.5)
	end
	return string.format("#%02x%02x%02x", mix(fr, br), mix(fg_, bg_), mix(fb, bb))
end

return M
