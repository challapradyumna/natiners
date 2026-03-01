package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Code-Hex/vz/v3"
)

func main() {
	// 1. Bootloader
	bootLoader, err := vz.NewLinuxBootLoader(
		"vmlinuz",
		vz.WithCommandLine("console=hvc0 root=/dev/vda1"),
		vz.WithInitrd("initrd.img"),
	)
	if err != nil {
		log.Fatal("Bootloader error: ", err)
	}

	// 2. Base Configuration
	config, err := vz.NewVirtualMachineConfiguration(bootLoader, 2, 2*1024*1024*1024)
	if err != nil {
		log.Fatal("Config error: ", err)
	}

	// 3. Storage
	diskAttachment, err := vz.NewDiskImageStorageDeviceAttachment("disk.raw", false)
	if err != nil {
		log.Fatal(err)
	}
	storageConfig, _ := vz.NewVirtioBlockDeviceConfiguration(diskAttachment)
	// v3 Method:
	config.SetStorageDevicesVirtualMachineConfiguration([]vz.StorageDeviceConfiguration{storageConfig})

	// 4. Network
	networkAttachment, _ := vz.NewNATNetworkDeviceAttachment()
	networkConfig, _ := vz.NewVirtioNetworkDeviceConfiguration(networkAttachment)
	// FIX: Use the specific slice type the setter expects
	config.SetNetworkDevicesVirtualMachineConfiguration([]vz.NetworkDeviceConfiguration{networkConfig})

	// 5. Serial Console
	consoleAttachment, err := vz.NewFileHandleSerialPortAttachment(os.Stdin, os.Stdout)
	if err != nil {
		log.Fatal(err)
	}
	serialConfig, _ := vz.NewVirtioConsoleDeviceSerialPortConfiguration(consoleAttachment)
	config.SetSerialPortsVirtualMachineConfiguration([]*vz.VirtioConsoleDeviceSerialPortConfiguration{serialConfig})

	// 6. Start the VM
	vm, err := vz.NewVirtualMachine(config)
	if err != nil {
		log.Fatal("VM creation error: ", err)
	}

	if err := vm.Start(); err != nil {
		log.Fatal("Start error: ", err)
	}

	fmt.Println("🚀 VM Started! Press Ctrl+C to stop.")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
}
