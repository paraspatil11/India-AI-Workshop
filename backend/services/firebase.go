package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"appdirect-ai-workshop/config"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

var FirestoreClient *firestore.Client
var AuthClient *auth.Client

func InitializeFirebase(ctx context.Context) error {
	var opts []option.ClientOption

	// Try credentials JSON first (for Docker/K8s environments)
	if config.AppConfig.FirebaseCredentialsJSON != "" {
		opts = append(opts, option.WithCredentialsJSON([]byte(config.AppConfig.FirebaseCredentialsJSON)))
	} else if config.AppConfig.FirebaseCredentialsPath != "" {
		// Get the original path from config
		credPath := strings.TrimSpace(config.AppConfig.FirebaseCredentialsPath)
		
		// Fix malformed Windows paths that are missing backslashes
		// Pattern: C:Users... should be C:\Users...
		if len(credPath) >= 2 && credPath[1] == ':' {
			// Check if it's missing path separators after drive letter
			hasSep := len(credPath) > 2 && (credPath[2] == '\\' || credPath[2] == '/')
			
			if !hasSep {
				// Drive letter without path separator - try to reconstruct intelligently
				reconstructed := credPath[:2] + "\\" // Add C:\
				remaining := credPath[2:]
				
				// Common Windows folders to detect
				commonFolders := []string{"Users", "Program Files", "Windows", "ProgramData", "Downloads", "Documents", "Desktop"}
				
				// Find and fix folder boundaries
				for _, folder := range commonFolders {
					if idx := strings.Index(remaining, folder); idx >= 0 {
						// Add backslash before folder if not already present
						if idx > 0 && remaining[idx-1] != '\\' && remaining[idx-1] != '/' {
							remaining = remaining[:idx] + "\\" + remaining[idx:]
						}
					}
				}
				
				// Handle AI-Workshop-Kit pattern (appears twice in the path)
				if strings.Contains(remaining, "AI-Workshop-Kit") {
					// Split on first occurrence
					kitIdx := strings.Index(remaining, "AI-Workshop-Kit")
					reconstructed += remaining[:kitIdx]
					if !strings.HasSuffix(reconstructed, "\\") {
						reconstructed += "\\"
					}
					reconstructed += "AI-Workshop-Kit"
					
					// Check for second occurrence (folder name with date)
					afterFirst := remaining[kitIdx+len("AI-Workshop-Kit"):]
					if strings.Contains(afterFirst, "AI-Workshop-Kit") {
						secondIdx := strings.Index(afterFirst, "AI-Workshop-Kit")
						// Everything before second occurrence is part of folder name
						if secondIdx > 0 {
							reconstructed += afterFirst[:secondIdx] + "\\AI-Workshop-Kit"
							afterFirst = afterFirst[secondIdx+len("AI-Workshop-Kit"):]
						}
					} else {
						// Find where folder name ends (look for pattern like -20251122T061029Z-1-001)
						// Then next word-like sequence is likely a new folder
						for i := 0; i < len(afterFirst); i++ {
							// Look for uppercase letter after numbers/dashes (likely start of new folder)
							if i > 10 && afterFirst[i] >= 'A' && afterFirst[i] <= 'Z' {
								reconstructed += afterFirst[:i] + "\\" + afterFirst[i:]
								afterFirst = ""
								break
							}
						}
						if afterFirst != "" {
							reconstructed += afterFirst
						}
					}
				} else {
					reconstructed += remaining
				}
				
				// Ensure service-account.json extension
				if strings.Contains(reconstructed, "service-account") && !strings.Contains(reconstructed, ".json") {
					reconstructed = strings.Replace(reconstructed, "service-account", "service-account.json", 1)
				}
				
				// Normalize separators
				reconstructed = strings.ReplaceAll(reconstructed, "\\\\", "\\")
				reconstructed = strings.ReplaceAll(reconstructed, "/", "\\")
				
				credPath = reconstructed
			}
		}
		
		// Normalize path separators - replace forward slashes with OS-specific separators
		credPath = filepath.FromSlash(credPath)
		
		// Check if it's an absolute path (Windows drive letter or Unix /)
		isAbsPath := filepath.IsAbs(credPath)
		
		// On Windows, also check for drive letter pattern
		if !isAbsPath && len(credPath) >= 2 && credPath[1] == ':' {
			// Looks like a Windows absolute path but filepath.IsAbs might not recognize it
			isAbsPath = true
		}
		
		if !isAbsPath {
			// Relative path - resolve relative to backend directory
			wd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current directory: %w", err)
			}
			
			// Ensure we're resolving from backend directory
			if strings.HasSuffix(wd, "backend") || strings.Contains(filepath.Base(wd), "backend") {
				credPath = filepath.Join(wd, credPath)
			} else {
				// Try backend subdirectory
				backendPath := filepath.Join(wd, "backend", credPath)
				if _, err := os.Stat(backendPath); err == nil {
					credPath = backendPath
				} else {
					credPath = filepath.Join(wd, credPath)
				}
			}
		}
		
		// Clean the path to normalize separators and remove unnecessary elements
		credPath = filepath.Clean(credPath)
		
		// Convert to absolute path if not already
		var err error
		if !filepath.IsAbs(credPath) {
			credPath, err = filepath.Abs(credPath)
			if err != nil {
				return fmt.Errorf("failed to resolve credentials path: %w", err)
			}
		}
		
		// Check if file exists
		if _, err := os.Stat(credPath); os.IsNotExist(err) {
			// Try to find the file in common locations
			baseName := filepath.Base(credPath)
			
			// Try 1: backend directory
			wd, _ := os.Getwd()
			backendDir := filepath.Join(wd, "backend")
			altPath1 := filepath.Join(backendDir, baseName)
			
			// Try 2: original path with proper separators reconstructed
			originalPath := config.AppConfig.FirebaseCredentialsPath
			var altPath2 string
			if strings.HasPrefix(originalPath, "C:") && !strings.Contains(originalPath, "\\") && !strings.Contains(originalPath, "/") {
				// Reconstruct Windows path by inserting backslashes before common folder names
				reconstructed := originalPath
				
				// Common Windows folders to detect and fix
				folders := []string{"Users", "HP", "Downloads", "Documents", "Desktop", "Program Files", "AI-Workshop-Kit"}
				
				// Insert backslashes before folder names
				for _, folder := range folders {
					reconstructed = strings.ReplaceAll(reconstructed, folder, "\\"+folder)
				}
				
				// Handle the specific case: AI-Workshop-Kit appears twice
				// First occurrence: AI-Workshop-Kit-20251122T061029Z-1-001
				// Second occurrence: AI-Workshop-Kit (as folder name)
				if strings.Count(reconstructed, "AI-Workshop-Kit") > 1 {
					// Find the second occurrence and ensure it's separated
					firstIdx := strings.Index(reconstructed, "\\AI-Workshop-Kit")
					if firstIdx >= 0 {
						afterFirst := reconstructed[firstIdx+len("\\AI-Workshop-Kit"):]
						// Look for the next occurrence
						secondIdx := strings.Index(afterFirst, "AI-Workshop-Kit")
						if secondIdx > 0 {
							// Insert backslash before second occurrence
							reconstructed = reconstructed[:firstIdx+len("\\AI-Workshop-Kit")+secondIdx] + "\\" + reconstructed[firstIdx+len("\\AI-Workshop-Kit")+secondIdx:]
						}
					}
				}
				
				// Fix service-account.json extension if missing
				if strings.Contains(reconstructed, "service-account") && !strings.Contains(reconstructed, ".json") {
					reconstructed = strings.Replace(reconstructed, "service-account", "service-account.json", 1)
				}
				
				// Normalize separators
				reconstructed = strings.ReplaceAll(reconstructed, "\\\\", "\\")
				reconstructed = filepath.Clean(reconstructed)
				
				altPath2 = reconstructed
			}
			
			// Check alternative paths
			foundPath := ""
			if _, err := os.Stat(altPath1); err == nil {
				foundPath = altPath1
			} else if altPath2 != "" && altPath2 != credPath {
				if _, err := os.Stat(altPath2); err == nil {
					foundPath = altPath2
				}
			}
			
			if foundPath != "" {
				credPath = foundPath
			} else {
				// Provide helpful error with suggestions
				return fmt.Errorf(
					"firebase credentials file not found.\n"+
						"  Original path in .env: %s\n"+
						"  Resolved path: %s\n"+
						"  Tried alternatives: %s, %s\n"+
						"  \n"+
						"  SOLUTION: Copy service-account.json to backend/ directory and use:\n"+
						"  FIREBASE_SERVICE_ACCOUNT_PATH=./service-account.json",
					config.AppConfig.FirebaseCredentialsPath, credPath, altPath1, altPath2)
			}
		}
		
		opts = append(opts, option.WithCredentialsFile(credPath))
	} else if credsPath := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"); credsPath != "" {
		// Fallback to default credentials (for local development with gcloud CLI)
		opts = append(opts, option.WithCredentialsFile(credsPath))
	} else {
		return fmt.Errorf("firebase credentials not provided. Set FIREBASE_SERVICE_ACCOUNT_PATH or FIREBASE_CREDENTIALS_JSON in .env file")
	}

	conf := &firebase.Config{
		ProjectID: config.AppConfig.FirebaseProjectID,
	}

	app, err := firebase.NewApp(ctx, conf, opts...)
	if err != nil {
		return fmt.Errorf("error initializing firebase app: %w", err)
	}

	FirestoreClient, err = app.Firestore(ctx)
	if err != nil {
		return fmt.Errorf("error initializing firestore client: %w", err)
	}

	AuthClient, err = app.Auth(ctx)
	if err != nil {
		// Auth client is optional, so we don't fail if it's not available
		fmt.Printf("Warning: could not initialize auth client: %v\n", err)
	}

	return nil
}

func CloseFirebase() error {
	if FirestoreClient != nil {
		return FirestoreClient.Close()
	}
	return nil
}

func GetFirestoreClient() *firestore.Client {
	return FirestoreClient
}

// Helper function to convert Firestore document to JSON
func DocumentToJSON(doc *firestore.DocumentSnapshot, target interface{}) error {
	return doc.DataTo(target)
}

// Helper function to check if credentials JSON is valid
func ValidateCredentialsJSON(credentialsJSON string) error {
	var creds map[string]interface{}
	return json.Unmarshal([]byte(credentialsJSON), &creds)
}

