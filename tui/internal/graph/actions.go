package graph

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

// GraphBetaBase is the base URL for Microsoft Graph beta API calls.
// Tests can override this to point at an httptest.NewServer.
var GraphBetaBase = "https://graph.microsoft.com/beta"

// SyncDevice triggers an Intune sync for the specified device.
func SyncDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/syncDevice", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// RebootDevice sends a reboot command to the specified device.
func RebootDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/rebootNow", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// RetireDevice initiates a retire action on the specified device.
// This removes company data while leaving personal data intact.
func RetireDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/retire", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// WipeDevice initiates a full wipe of the specified device.
// This factory-resets the device, removing all data.
func WipeDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/wipe", GraphBetaBase, deviceID)
	body := []byte(`{"keepEnrollmentData":false,"keepUserData":false}`)
	return postAction(token, url, body)
}

// RemoteLockDevice sends a remote lock command to the specified device.
func RemoteLockDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/remoteLock", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// ResetPasscodeDevice resets the passcode on the specified device.
func ResetPasscodeDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/resetPasscode", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// LocateDevice triggers a locate action on the specified device.
func LocateDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/locateDevice", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// ShutDownDevice sends a shut down command to the specified device.
func ShutDownDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/shutDown", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// DisableLostModeDevice disables lost mode on the specified device.
func DisableLostModeDevice(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/disableLostMode", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// BypassActivationLock bypasses the activation lock on the specified device.
func BypassActivationLock(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/bypassActivationLock", GraphBetaBase, deviceID)
	return postAction(token, url, nil)
}

// CollectDiagnostics initiates a diagnostic log collection on the specified device.
func CollectDiagnostics(token, deviceID string) error {
	url := fmt.Sprintf("%s/deviceManagement/managedDevices/%s/createDeviceLogCollectionRequest", GraphBetaBase, deviceID)
	body := []byte(`{"templateId":"GenericDevice"}`)
	return postAction(token, url, body)
}

// postAction sends a POST request to a Graph API action endpoint.
func postAction(token, url string, body []byte) error {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(http.MethodPost, url, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create action request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("action request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("action failed with status %d: %s", resp.StatusCode, truncateError(respBody))
	}

	return nil
}
