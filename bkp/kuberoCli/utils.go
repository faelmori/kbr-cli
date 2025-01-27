package kuberoCli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func SanitizePath(basePath, inputPath string) (string, error) {

	cleanPath := filepath.Clean(inputPath)

	fullPath := filepath.Join(basePath, cleanPath)

	if !strings.HasPrefix(fullPath, filepath.Clean(basePath)+string(filepath.Separator)) {
		return "", errors.New("invalid file path")
	}

	return fullPath, nil
}

func EnsureDir(path string, perm os.FileMode, userGroup []string) error {
	basePath := filepath.Dir(path)
	targetPath := filepath.Base(path)
	pathSSanitized, pathSSanitizedErr := SanitizePath(basePath, targetPath)
	if pathSSanitizedErr != nil {
		return pathSSanitizedErr
	}

	cmdCheckDir := exec.Command("test", "-d", pathSSanitized)
	cmdCheckDirErr := cmdCheckDir.Run()
	if cmdCheckDirErr == nil {
		return nil
	}

	cmdPathUser := exec.Command("mkdir", "-p", pathSSanitized)
	cmdPathUserErr := cmdPathUser.Run()
	if cmdPathUserErr != nil {
		cmdPathRoot := exec.Command("sudo", "mkdir", "-p", pathSSanitized)
		cmdPathRootErr := cmdPathRoot.Run()
		if cmdPathRootErr != nil {
			return fmt.Errorf("error creating directory: %w", cmdPathRootErr)
		}

		if len(userGroup) > 0 {
			cmdChown := exec.Command("sudo", "chown", strings.Join(userGroup, ":"), pathSSanitized)
			cmdChownErr := cmdChown.Run()
			if cmdChownErr != nil {
				return fmt.Errorf("error setting directory owner: %v", cmdChownErr)
			}
		}

		permOp := perm
		if permOp == 0 {
			permOp = os.ModePerm
		}

		cmdChmod := exec.Command("sudo", "chmod", strconv.Itoa(int(permOp)), pathSSanitized)
		cmdChmodErr := cmdChmod.Run()
		if cmdChmodErr != nil {
			return fmt.Errorf("error setting directory permissions: %w", cmdChmodErr)
		}
	}
	return nil
}

func GetPrimaryUser() (string, error) {
	cmd := exec.Command("id", "-un")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("error getting primary user: %v", err)
	}
	user := strings.TrimSpace(string(output))
	return user, nil
}

func GetPrimaryGroup() (string, error) {
	cmd := exec.Command("id", "-gn")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("error getting primary group: %v", err)
	}
	group := strings.TrimSpace(string(output))
	return group, nil
}

func GetGroups() ([]string, error) {
	cmd := exec.Command("id", "-G")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("error getting groups: %v", err)
	}
	groups := strings.Split(strings.TrimSpace(string(output)), " ")
	return groups, nil
}

func createTempDirTree() error {
	tempDir := os.Getenv("XDG_CACHE_HOME")
	if tempDir == "" {
		tempDir = os.Getenv("HOME")
		if tempDir == "" {
			tempDir = "/tmp"
		}
		tempDir = filepath.Join(tempDir, ".cache")
	}

	primaryUser, primaryUserErr := GetPrimaryUser()
	if primaryUserErr != nil {
		return primaryUserErr
	}
	primaryGroup, primaryGroupErr := GetPrimaryGroup()
	if primaryGroupErr != nil {
		return primaryGroupErr
	}
	owners := []string{primaryUser, primaryGroup}

	// Ensure the .cache directory exists
	tempDirBaseErr := EnsureDir(tempDir, 0777, owners)
	if tempDirBaseErr != nil {
		return tempDirBaseErr
	}

	// Ensure the kubex directory exists inside .cache
	tempDir = filepath.Join(tempDir, "kubex")
	tempDirKubexErr := EnsureDir(tempDir, 0777, owners)
	if tempDirKubexErr != nil {
		return tempDirKubexErr
	}

	// Ensure the kbx directory exists inside kubex
	tempDir = filepath.Join(tempDir, "kbx")
	tempDirKbxErr := EnsureDir(tempDir, 0777, owners)
	if tempDirKbxErr != nil {
		return tempDirKbxErr
	}

	_ = os.Setenv("KBX_TEMP_DIR", tempDir)

	return nil
}

func EnsureTempDir() error {
	tempDir := os.Getenv("KBX_TEMP_DIR")
	if tempDir == "" {
		createTempDirTreeErr := createTempDirTree()
		if createTempDirTreeErr != nil {
			return createTempDirTreeErr
		}
		tempDir = os.Getenv("KBX_TEMP_DIR")
		if tempDir == "" {
			return errors.New("error ensuring temporary directory")
		}
	}

	SocketPath := filepath.Join(tempDir, "kbx.sock")
	_ = os.Setenv("KBX_UNIX_SOCK_FILE", SocketPath)

	SocketPidPath := filepath.Join(tempDir, "unixz.pid")
	_ = os.Setenv("KBX_UNIX_PID_FILE", SocketPidPath)

	SrvLogFilePath := filepath.Join(tempDir, "unix.log")
	_ = os.Setenv("KBX_UNIX_LOG_FILE", SrvLogFilePath)

	TcpLogFilePath := filepath.Join(tempDir, "tcp.log")
	_ = os.Setenv("KBX_TCP_LOG_FILE", TcpLogFilePath)

	CliLogFilePath := filepath.Join(tempDir, "cli.log")
	_ = os.Setenv("KBX_CLI_LOG_FILE", CliLogFilePath)

	return nil
}

func GetTempDir() (string, error) {
	tempDir := os.Getenv("KBX_TEMP_DIR")
	if tempDir == "" {
		tempDirErr := EnsureTempDir()
		if tempDirErr != nil {
			return "", tempDirErr
		}
		tempDir = os.Getenv("KBX_TEMP_DIR")
		if tempDir == "" {
			return "", errors.New("error getting temporary directory")
		}
	}
	return tempDir, nil
}

func GetWorkDir() (string, error) {
	cwd := os.Getenv("KBX_CWD")
	if cwd == "" {
		homeDir, _ := os.UserHomeDir()
		if homeDir == "" {
			homedirCmd := exec.Command("echo", "$HOME")
			homedirOut, _ := homedirCmd.Output()
			homeDir = strings.TrimSpace(string(homedirOut))
			if homeDir == "" {
				homeDir, _ = os.Getwd()
			}
		}
		homeDir = filepath.Join(homeDir, ".kubex", "kbx")
		ensureHomeDirErr := EnsureDir(homeDir, 0777, []string{})
		if ensureHomeDirErr != nil {
			return "", ensureHomeDirErr
		}
		cwd = homeDir
	}
	return cwd, nil
}

func GetKubexDir() (string, error) {
	cwd := os.Getenv("KBX_CWD")
	if cwd == "" {
		homeDir, _ := os.UserHomeDir()
		if homeDir == "" {
			homedirCmd := exec.Command("echo", "$HOME")
			homedirOut, _ := homedirCmd.Output()
			homeDir = strings.TrimSpace(string(homedirOut))
			if homeDir == "" {
				homeDir, _ = os.Getwd()
			}
		}
		homeDir = filepath.Join(homeDir, ".kubex")
		ensureHomeDirErr := EnsureDir(homeDir, 0777, []string{})
		if ensureHomeDirErr != nil {
			return "", ensureHomeDirErr
		}
		cwd = homeDir
	}
	return cwd, nil
}

func GetHomeDir() (string, error) {
	homeDir := os.Getenv("HOME")
	if homeDir == "" {
		homeDirCmd := exec.Command("echo", "$HOME")
		homeDirOut, _ := homeDirCmd.Output()
		homeDir = strings.TrimSpace(string(homeDirOut))
		if homeDir == "" {
			homeDir, _ = os.UserHomeDir()
			if homeDir == "" {
				primaryUserName, primaryUserNameErr := GetPrimaryUser()
				if primaryUserNameErr != nil {
					return "", primaryUserNameErr
				}
				homeDir = filepath.Join("/home", primaryUserName)
				if _, err := os.Stat(homeDir); os.IsNotExist(err) {
					homeDir = filepath.Join("/Users", primaryUserName)
					if _, err := os.Stat(homeDir); os.IsNotExist(err) {
						homeDir = filepath.Join("/root")
						if _, err := os.Stat(homeDir); os.IsNotExist(err) {
							return "", errors.New("error getting home directory")
						}
					}
				}
			}
		}
	}
	return homeDir, nil
}

func ListFiles(path string, pattern string) ([]string, error) {
	var files []string
	err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.Contains(info.Name(), pattern) {
			files = append(files, filePath)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
