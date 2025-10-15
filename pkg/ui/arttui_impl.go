package ui

import (
	"fmt"
	"time"

	"github.com/arttui/arttui"
	"github.com/arttui/arttui/color"
)

type ARTTUIInterface struct {
	art *arttui.ARTTUI
}

func NewARTTUI() *ARTTUIInterface {
	return &ARTTUIInterface{
		art: arttui.New(),
	}
}

func (a *ARTTUIInterface) ShowBanner() {
	a.Clear()
	
	// Start with animated typing effect for banner
	typewriter := a.art.Animation.Typewriter("Starting NixOS Updater", 50*time.Millisecond)
	typewriter.Start()
	time.Sleep(2 * time.Second)
	typewriter.Stop()
	fmt.Print("\n\n")
	
	// Generate clean ASCII art for "NIXOS"
	nixosArt := a.art.ASCII.Generate("NIXOS")
	
	// Apply beautiful colors without box
	coloredBanner := color.TerminalBrightCyan.ToANSI() + nixosArt + color.Reset()
	fmt.Println(coloredBanner)
	
	// Add subtitle and description
	fmt.Println(color.TerminalBrightGreen.ToANSI() + "🚀 System Updater v2.0" + color.Reset())
	fmt.Println(color.TerminalYellow.ToANSI() + "Smart flake updates with change detection" + color.Reset())
	fmt.Println()
	
	time.Sleep(1000 * time.Millisecond)
}

func (a *ARTTUIInterface) ShowProgress(current, total int, description string) {
	progress := float64(current) / float64(total)
	
	// Use round progress bar
	pb := a.art.Components.RoundProgressBar(50)
	pb.SetProgress(progress)
	
	// Apply color based on progress
	var progressColor color.TerminalColor
	if progress < 0.3 {
		progressColor = color.TerminalRed
	} else if progress < 0.7 {
		progressColor = color.TerminalYellow
	} else {
		progressColor = color.TerminalGreen
	}
	
	coloredBar := progressColor.ToANSI() + pb.Render() + color.Reset()
	percentage := int(progress * 100)
	
	// Add sparkle effects for completed sections
	sparkles := ""
	if current > 0 {
		sparkles = "✨"
	}
	if current > total/2 {
		sparkles += "⭐"
	}
	if current == total {
		sparkles += "🎉"
	}
	
	// Clear line and show enhanced progress
	fmt.Print("\033[2K\r")
	fmt.Printf("🚀 Step %d/%d %s %s%d%% %s - %s", 
		current, total, coloredBar, sparkles, percentage, sparkles, 
		color.TerminalBrightCyan.ToANSI() + description + color.Reset())
	
	// Add newline when complete
	if current == total {
		fmt.Println()
	}
}

func (a *ARTTUIInterface) ShowStep(step int, total int, title, description string) {
	// Create animated step display
	fmt.Println()
	
	// Step header with gradient
	stepHeader := fmt.Sprintf("🔧 Step %d of %d: %s", step, total, title)
	// Using simple coloring for now, but ARTTUI needs better gradient support
	coloredHeader := color.TerminalBrightBlue.ToANSI() + stepHeader + color.Reset()
	fmt.Println(coloredHeader)
	
	// Create enhanced status card
	stepCard := []map[string]string{
		{
			"title":       "▶️ " + title,
			"description": "📝 " + description,
			"step":        fmt.Sprintf("🎯 Progress: %d/%d", step, total),
			"status":      "🔄 Running",
		},
	}
	
	cards := a.art.Components.ColoredCards(stepCard, color.TerminalBrightBlue.ToANSI())
	fmt.Println(cards)
	
	// Add a simple separator
	fmt.Println(color.TerminalBrightBlue.ToANSI() + "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" + color.Reset())
}

func (a *ARTTUIInterface) ShowSuccess(message string) {
	successText := color.TerminalBrightGreen.ToANSI() + "✅ " + message + color.Reset()
	fmt.Println(successText)
}

func (a *ARTTUIInterface) ShowError(message string) {
	errorText := color.TerminalBrightRed.ToANSI() + "❌ " + message + color.Reset()
	fmt.Println(errorText)
}

func (a *ARTTUIInterface) ShowWarning(message string) {
	warningText := color.TerminalBrightYellow.ToANSI() + "⚠️  " + message + color.Reset()
	fmt.Println(warningText)
}

func (a *ARTTUIInterface) ShowInfo(message string) {
	infoText := color.TerminalBrightCyan.ToANSI() + "ℹ️  " + message + color.Reset()
	fmt.Println(infoText)
}

func (a *ARTTUIInterface) ShowSkipped(message string) {
	skippedText := color.TerminalBrightMagenta.ToANSI() + "⏭️  " + message + color.Reset()
	fmt.Println(skippedText)
}

func (a *ARTTUIInterface) ShowSpinner(message string) {
	// Use pulse spinner for visual appeal
	spinner := a.art.Animation.PulseSpinner(120 * time.Millisecond)
	spinner.Start()
	
	fmt.Print("🔄 " + message)
	time.Sleep(2 * time.Second)
	spinner.Stop()
	
	fmt.Print(" ✅ Complete!\n")
}

// ShowOperationOverview displays a beautiful overview using StatusList
func (a *ARTTUIInterface) ShowOperationOverview(operations []string) {
	if len(operations) == 0 {
		return
	}
	
	// Create title with simple coloring
	title := "📋 Operation Overview"
	coloredTitle := color.TerminalBrightBlue.ToANSI() + title + color.Reset()
	fmt.Println(coloredTitle)
	fmt.Println()
	
	// Use StatusList component from ARTTUI
	statusList := a.art.Components.StatusList()
	
	// Add each operation to the status list
	for i, op := range operations {
		label := fmt.Sprintf("Operation %d: %s", i+1, op)
		statusList.Add(label, "Pending", color.TerminalBrightYellow.ToANSI())
	}
	
	// Display the status list
	fmt.Println(statusList.Render())
	fmt.Println()
	
	// Add simple countdown
	for i := 3; i > 0; i-- {
		fmt.Printf("\r🚀 Starting in %d...", i)
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Print("\r🎉 Let's go!     \n\n")
}

func (a *ARTTUIInterface) ShowStatusList(items []StatusItem) {
	statusList := a.art.Components.StatusList()
	
	for _, item := range items {
		var statusColor string
		switch item.Status {
		case "completed", "success", "done":
			statusColor = color.TerminalBrightGreen.ToANSI()
		case "running", "in-progress":
			statusColor = color.TerminalBrightYellow.ToANSI()
		case "failed", "error":
			statusColor = color.TerminalBrightRed.ToANSI()
		case "skipped":
			statusColor = color.TerminalBrightMagenta.ToANSI()
		default:
			statusColor = color.TerminalBrightBlue.ToANSI()
		}
		
		statusList.Add(item.Label, item.Status, statusColor)
	}
	
	fmt.Println(statusList.Render())
}

func (a *ARTTUIInterface) ShowOperationCards(operations []OperationCard) {
	cards := []map[string]string{}
	
	for _, op := range operations {
		card := map[string]string{
			"title":       op.Name,
			"description": op.Description,
			"status":      op.Status,
			"duration":    op.Duration,
		}
		cards = append(cards, card)
	}
	
	result := a.art.Components.ColoredCards(cards, color.TerminalBrightBlue.ToANSI())
	fmt.Println(result)
}

func (a *ARTTUIInterface) Clear() {
	fmt.Print("\033[H\033[2J")
}

func (a *ARTTUIInterface) ShowFinalSummary(successful bool, message string) {
	fmt.Println()
	
	// Create separator with stars
	fmt.Println(color.TerminalBrightYellow.ToANSI() + "⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐⭐" + color.Reset())
	fmt.Println()
	
	if successful {
		// Animated success sequence
		successSpinner := a.art.Animation.PulseSpinner(200 * time.Millisecond)
		successSpinner.Start()
		fmt.Print("🎉 Finalizing...")
		time.Sleep(1 * time.Second)
		successSpinner.Stop()
		fmt.Println(" Complete!")
		
		// Success with simple coloring
		successMessage := color.TerminalBrightGreen.ToANSI() + "✨🎉 " + message + " 🎉✨" + color.Reset()
		fmt.Println(successMessage)
		
		// Simple success message instead of broken ASCII art
		successMsg := "SUCCESS!"
		fmt.Println(color.TerminalBrightGreen.ToANSI() + "🎊 " + successMsg + " 🎊" + color.Reset())
		
		// Add celebratory statistics box
		statsContent := "🚀 Mission Accomplished!\n" +
			"⚡ All operations completed successfully\n" +
			"🔧 System updated and optimized\n" +
			"✅ Ready for productive use!"
		
		statsBox := a.art.Components.Box(statsContent, 60)
		fmt.Println(color.TerminalBrightGreen.ToANSI() + statsBox + color.Reset())
		
	} else {
		// Error animation
		errorSpinner := a.art.Animation.PulseSpinner(150 * time.Millisecond)
		errorSpinner.Start()
		fmt.Print("💥 Processing error...")
		time.Sleep(1 * time.Second)
		errorSpinner.Stop()
		fmt.Println(" Done!")
		
		// Error with simple coloring
		errorMessage := color.TerminalBrightRed.ToANSI() + "🚨 " + message + " 🚨" + color.Reset()
		fmt.Println(errorMessage)
		
		// Simple error message instead of broken ASCII art
		errorMsg := "ERROR!"
		fmt.Println(color.TerminalBrightRed.ToANSI() + "💥 " + errorMsg + " 💥" + color.Reset())
		
		// Add troubleshooting box
		troubleshootContent := "🔧 Troubleshooting Info:\n" +
			"📝 Check logs for detailed error information\n" +
			"🔄 Consider running with --dry-run first\n" +
			"🆘 Use rollback if system state is unstable"
		
		troubleshootBox := a.art.Components.Box(troubleshootContent, 65)
		fmt.Println(color.TerminalBrightRed.ToANSI() + troubleshootBox + color.Reset())
	}
	
	// Final separator
	fmt.Println()
	fmt.Println(color.TerminalBrightMagenta.ToANSI() + "════════════════════════════════════════════════════════════════════════════════" + color.Reset())
	
	// Timestamp
	timestamp := time.Now().Format("🕐 Completed at 15:04:05 on 2006-01-02")
	coloredTimestamp := color.TerminalBrightYellow.ToANSI() + timestamp + color.Reset()
	fmt.Println(coloredTimestamp)
}

// Helper types for the new methods
type StatusItem struct {
	Label  string
	Status string
}

type OperationCard struct {
	Name        string
	Description string
	Status      string
	Duration    string
}

type OperationStatus struct {
	Name   string
	Status string
}

// ShowLiveOperation displays real-time operation status with animations
func (a *ARTTUIInterface) ShowLiveOperation(operationName string) {
	// Start with a pulsing indicator
	fmt.Print("\033[2K\r") // Clear line
	pulseSpinner := a.art.Animation.PulseSpinner(150 * time.Millisecond)
	pulseSpinner.Start()
	
	coloredName := color.TerminalBrightCyan.ToANSI() + operationName + color.Reset()
	fmt.Printf("⚡ Executing: %s", coloredName)
	
	// Let it pulse for visual feedback
	time.Sleep(300 * time.Millisecond)
	pulseSpinner.Stop()
}

// ShowOperationsStatus displays current status of all operations using StatusList
func (a *ARTTUIInterface) ShowOperationsStatus(operations []OperationStatus) {
	if len(operations) == 0 {
		return
	}
	
	fmt.Println()
	fmt.Println(color.TerminalBrightBlue.ToANSI() + "📊 Operations Status" + color.Reset())
	fmt.Println()
	
	// Use StatusList component from ARTTUI
	statusList := a.art.Components.StatusList()
	
	// Add each operation to the status list with appropriate colors
	for _, op := range operations {
		var statusColor string
		switch op.Status {
		case "completed", "success", "done":
			statusColor = color.TerminalBrightGreen.ToANSI()
		case "running", "in-progress":
			statusColor = color.TerminalBrightYellow.ToANSI()
		case "failed", "error":
			statusColor = color.TerminalBrightRed.ToANSI()
		case "skipped":
			statusColor = color.TerminalBrightMagenta.ToANSI()
		default:
			statusColor = color.TerminalBrightBlue.ToANSI()
		}
		
		statusList.Add(op.Name, op.Status, statusColor)
	}
	
	// Display the status list
	fmt.Println(statusList.Render())
	fmt.Println()
}

// ShowLiveProgressStatus displays live updating status list during execution
func (a *ARTTUIInterface) ShowLiveProgressStatus(operationNames []string, operationStatuses []string) {
	// Clear previous display
	fmt.Print("\033[2J\033[H") // Clear screen and go to top
	
	// Show header
	fmt.Println(color.TerminalBrightBlue.ToANSI() + "🔄 Live Operations Progress" + color.Reset())
	fmt.Println()
	
	// Use StatusList component from ARTTUI
	statusList := a.art.Components.StatusList()
	
	// Add each operation to the status list with appropriate colors and icons
	for i, name := range operationNames {
		if i >= len(operationStatuses) {
			break
		}
		
		status := operationStatuses[i]
		var statusColor string
		var statusIcon string
		
		switch status {
		case "completed", "success", "done":
			statusColor = color.TerminalBrightGreen.ToANSI()
			statusIcon = "✅ " + status
		case "running", "in-progress":
			statusColor = color.TerminalBrightYellow.ToANSI()
			statusIcon = "🔄 " + status
		case "failed", "error":
			statusColor = color.TerminalBrightRed.ToANSI()
			statusIcon = "❌ " + status
		case "skipped":
			statusColor = color.TerminalBrightMagenta.ToANSI()
			statusIcon = "⏭️ " + status
		case "pending":
			statusColor = color.TerminalBrightBlue.ToANSI()
			statusIcon = "⏳ " + status
		default:
			statusColor = color.TerminalBrightBlue.ToANSI()
			statusIcon = "📋 " + status
		}
		
		statusList.Add(name, statusIcon, statusColor)
	}
	
	// Display the status list
	fmt.Println(statusList.Render())
	fmt.Println()
}

// ShowOperationComplete marks an operation as completed with celebration
func (a *ARTTUIInterface) ShowOperationComplete(operationName string, duration time.Duration) {
	fmt.Print("\033[2K\r") // Clear line
	
	// Quick celebration animation with pulse spinner
	celebration := a.art.Animation.PulseSpinner(100 * time.Millisecond)
	celebration.Start()
	time.Sleep(200 * time.Millisecond)
	celebration.Stop()
	
	coloredName := color.TerminalBrightGreen.ToANSI() + operationName + color.Reset()
	durationStr := color.TerminalBrightYellow.ToANSI() + duration.Round(time.Millisecond).String() + color.Reset()
	
	fmt.Printf("✨ Completed: %s (%s)\n", coloredName, durationStr)
}

// Legacy methods for backward compatibility
func (a *ARTTUIInterface) ShowBox(title, content string) {
	box := a.art.Components.Box(content, 60)
	fmt.Printf("%s\n%s\n", title, box)
}