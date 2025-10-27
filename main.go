package main

import (
	"os"
)

type Directories struct {
		"~/.config/"		
		"~/.authinfo.gpg"		
		"~/.gnupg/"		
		"~/.password-store/"		
		"~/.ssh/"		
		"~/Accounting/"
		"~/Catholic/"
		"~/Documents/"		
		"~/Downloads/"		
		"~/Library/"
		"~/Media/"		
		"~/Pictures/"		
		"~/Projects/"		
		"~/Revere/"		
		"~/nixos-config/"		
		"~/org/"		
		"~/secrets/"		
}

// Backup with rsync to local ssd plugged into machine
func BackupRsync(params) returnType {
		
}

// Backup to offsite destination - Hetzner storagebox
func BackupRestic(params) returnType {
		
}
