package main

import (
	"charm.land/lipgloss/v2"
)

var (
	inactiveBorder = lipgloss.Color("240")
	inactiveTitle  = lipgloss.Color("245")
	activeAccent   = lipgloss.Color("212")
	activeTask     = lipgloss.Color("117")
)

var (
	labelStyle     = lipgloss.NewStyle().Bold(true).Foreground(activeAccent)
	helpStyle      = lipgloss.NewStyle().Foreground(inactiveTitle)
	statusStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("114")).Bold(true)
	statusErrStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)

var columnColors = []string{
	"245", // inactive
	// "65",  // eucalyptus
	"179", // antique gold
	"73",  // muted turquoise
	"141", // soft lavender
	"107", // muted leaf green
	// "180", // warm sand
	"68",  // dusty blue
	"173", // dusty terracotta
	// "150", // pale sage
	// "139", // dusty mauve
	"110", // soft blue
	"78",  // moss green
	"174", // muted rose
	"74",  // soft steel blue
	// "146", // muted lilac
	"215", // soft peach
	"109", // dusty cyan
	// "152", // powder blue
	"116", // pale turquoise
	"60",  // muted periwinkle
}
