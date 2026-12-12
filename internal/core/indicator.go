package core

type Indicator interface {
	Run(onReady func())
	SetStatus(text string)
	Quit()
}
