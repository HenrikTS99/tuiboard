package main

import "charm.land/lipgloss/v2"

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
