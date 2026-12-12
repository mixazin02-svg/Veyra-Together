package main

import "errors"

var onlyWindows = errors.New("Звук приложения доступен в Windows 11.")

func listApps() ([]soundApp, error)                                             { return nil, onlyWindows }
func captureApp(id string, done <-chan struct{}, emit func([]byte) error) error { return onlyWindows }
