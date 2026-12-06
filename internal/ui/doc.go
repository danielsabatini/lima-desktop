// Package ui holds the graphical interface. It is the only package that imports
// Fyne, and every text shown to the user is in English (FR-056).
//
// Fyne runs events and callbacks on a single goroutine. Code running on any
// other goroutine must change widgets only through fyne.Do.
package ui
