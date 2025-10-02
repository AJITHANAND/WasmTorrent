package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
)

const (
	EMSDK_GITHUB       	= "https://github.com/emscripten-core/emsdk.git"
	EMSDK_VERIFY_CONFIG = "upstream/verify_config.txt"
)


func GetEmscripten(repo string, path string, version string) error {

	r := &git.Repository{}
	err := error(nil)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		r, err = git.PlainClone(path, &git.CloneOptions{
			URL:      repo,
			Progress: os.Stdout,
		})
		if err != nil {
			return fmt.Errorf("failed to clone repository: %v", err)
		}
	}else{
		r, err = git.PlainOpen(path)
		if err != nil {
			return fmt.Errorf("failed to open repository: %v", err)
		}
	}
	w, err := r.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %v", err)
	}
	if err := w.Pull(&git.PullOptions{RemoteName: "origin"}); err != nil && err != git.NoErrAlreadyUpToDate {
		return fmt.Errorf("failed to pull latest changes: %v", err)
	}
	err = w.Checkout(&git.CheckoutOptions{
		Branch: plumbing.NewTagReferenceName(version),
	})
	if err != nil {
		return fmt.Errorf("failed to checkout version %s: %v", version, err)
	}
	return nil
}


func runCommand(name string, args ...string) error {
	fmt.Printf("Running command: %s %v\n", name, args)
	run := exec.Command(name, args...)
	run.Stdout = os.Stdout
	run.Stderr = os.Stderr
	return run.Run()
}

	

func InstallAndActivateEmscripten(path string, version string) error {
	emsdkPath := fmt.Sprintf("%s/emsdk", path)

	// emsdk install 
	if err := runCommand(emsdkPath, "install", version); err != nil {
		return fmt.Errorf("failed to install emscripten version %s: %v", version, err)
	}

	// emsdk activate
	if err := runCommand(emsdkPath, "activate", version); err != nil {
		return fmt.Errorf("failed to activate emscripten version %s: %v", version, err)
	}
	
	return nil
}


func WriteCurrentInstalledEmsdkVersion(path string, version string) error {
	versionFilePath := fmt.Sprintf("%s/%s", path, EMSDK_VERIFY_CONFIG)
	file, err := os.Create(versionFilePath)
	if err != nil {
		return fmt.Errorf("failed to create version file: %v", err)
	}
	defer file.Close()
	
	_, err = file.WriteString(version)
	if err != nil {
		return fmt.Errorf("failed to write version to file: %v", err)
	}
	return nil
}

func isAlreadyInstalled(path string, version string) bool {
	versionFilePath := fmt.Sprintf("%s/%s", path, EMSDK_VERIFY_CONFIG)
	data, err := os.ReadFile(versionFilePath)
	if err != nil {
		return false
	}
	currentVersion := string(data)
	return currentVersion == version
}



// usage : get_emscripten <path-to-install> <version>
func main(){
	if(len(os.Args) < 3){
		fmt.Println("Usage: get_emscripten <path-to-install> <version>")
		os.Exit(1)
	}

	path := os.Args[1]
	version := os.Args[2]

	if isAlreadyInstalled(path, version) {
		fmt.Printf("Emscripten (%s) is already installed at %s\n", version, path)
		return
	}
	err := GetEmscripten(EMSDK_GITHUB, path, version)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	err = InstallAndActivateEmscripten(path, version)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	err = WriteCurrentInstalledEmsdkVersion(path, version)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	fmt.Printf("Emscripten (%s) installed successfully at %s\n", version, path)

}