package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&ListFeatures{},
	&EnableFeatures{},
	&DisableFeatures{},
	&ListBoxes{},
	&CreateBox{},
}
