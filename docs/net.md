# List NIC

```go
package main

import (
	"context"
	"log"

	"github.com/shirou/gopsutil/v4/net"
)

func main() {
	log.Printf("[INFO] Pulse is running...")
	var ctx context.Context
	interfaces, err := net.InterfacesWithContext(ctx)
	if err != nil {
		log.Printf("[ERROR]: get interface: %v", err)
	}
	for _, intf := range interfaces {
		log.Printf("### Name: %s, Hardware Addr: %s, MTU: %d\n", intf.Name, intf.HardwareAddr, intf.MTU)
		for i, addr := range intf.Addrs {
			log.Printf("[%d]:Addr %s\n", i, addr.String())
		}

		log.Println("-------------------------------------\n")
	}
}
```
