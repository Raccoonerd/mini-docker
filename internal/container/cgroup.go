package container

import "os"

func setupCgroup(path string) error {
	if err := os.Mkdir(path, 0755); err != nil {
		return err
	}

	if err := os.WriteFile(path+"/memory.max", []byte("50M"), 0644); err != nil {
		return err
	}

	if err := os.WriteFile(path+"/memory.swap.max", []byte("0"), 0644); err != nil {
		return err
	}

	return os.WriteFile(path+"/cpu.max", []byte("50000 100000"), 0644)
}
