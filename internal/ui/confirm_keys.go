package ui

import tea "github.com/charmbracelet/bubbletea"

func (a *App) updateDeployConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		a.deployConfirm = false
		if p := a.currentProject(); p != nil {
			return a, a.runDeploy(p)
		}
	case "esc", "n", "N":
		a.deployConfirm = false
		a.statusMsg = "deploy cancelado"
	}
	return a, nil
}

func (a *App) updateContainerRemoveConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := a.currentProject()
	switch msg.String() {
	case "y", "Y":
		a.containerConfirmRemove = false
		if p != nil {
			if c, ok := a.selectedContainer(p); ok {
				return a, a.containerRemove(c)
			}
		}
	case "esc", "n", "N":
		a.containerConfirmRemove = false
		a.containerStatusMsg = "remove cancelado"
	}
	return a, nil
}

func (a *App) updateContainerClosePortConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := a.currentProject()
	switch msg.String() {
	case "y", "Y":
		a.containerConfirmClosePort = false
		if p != nil {
			c, okC := a.selectedContainer(p)
			port, okP := a.selectedContainerPort(p)
			if okC && okP {
				return a, a.containerClosePort(c, port.HostPort)
			}
		}
	case "esc", "n", "N":
		a.containerConfirmClosePort = false
		a.containerStatusMsg = "fechar porta cancelado"
	}
	return a, nil
}
