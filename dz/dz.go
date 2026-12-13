package dz

import "github.com/loissascha/dzli"

type DZ struct {
	Client     *dzli.Client
	Configured bool
}

func NewDZ() *DZ {
	client, err := dzli.Open()
	if err != nil {
		panic(err)
	}

	configured, err := client.IsConfigured()
	if err != nil {
		panic(err)
	}

	return &DZ{
		Client:     client,
		Configured: configured,
	}
}
