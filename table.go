package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"

	"github.com/olekukonko/tablewriter"
)

func runList(path string) error {
	inv, err := loadInventory(path)
	if err != nil {
		return err
	}

	sort.Slice(inv.Services, func(i, j int) bool {
		return inv.Services[i].Name < inv.Services[j].Name
	})

	fmt.Printf("cluster: %s (%d services)\n\n", inv.Cluster, len(inv.Services))

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Service", "Owner", "Env", "Port", "Health"})
	table.SetAutoWrapText(false)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetBorder(true)

	down := 0
	for _, s := range inv.Services {
		health := "up"
		if !s.Healthy {
			health = "DOWN"
			down++
		}
		table.Append([]string{
			s.Name,
			s.Owner,
			s.Env,
			strconv.Itoa(s.Port),
			health,
		})
	}
	table.Render()

	if down > 0 {
		fmt.Printf("\n%d service(s) reporting DOWN\n", down)
	}
	return nil
}

// renderKV prints an ordered key/value table, used for JWT claims.
func renderKV(header string, keys []string, values map[string]string) {
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{header, "Value"})
	table.SetAutoWrapText(false)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	for _, k := range keys {
		table.Append([]string{k, values[k]})
	}
	table.Render()
}
