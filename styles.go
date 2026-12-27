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
	categoryStyle  = lipgloss.NewStyle().Foreground(inactiveTitle).Width(9)
)

var columnColors = []string{
	"245", // inactive grey (quiet / Not Now)
	"179", // antique gold
	"68",  // dusty blue
	"78",  // moss green
	"101", // olive grey
	"65",  // dark sage
	"72",  // sea green
	"66",  // dim teal
	"109", // dusty cyan
	"103", // slate blue-grey
	"60",  // muted periwinkle
	"96",  // muted plum
	"139", // dusty mauve
	"174", // muted rose
	"173", // dusty terracotta
}
