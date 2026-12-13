package dz

import "github.com/loissascha/dzli"

type DZ struct {
	client     *dzli.Client
	configured bool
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
		client:     client,
		configured: configured,
	}
}
