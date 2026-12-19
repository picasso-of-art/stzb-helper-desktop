package main

// Remaining bound methods whose bodies are still being reconstructed.
// Keeping them present means the shipped frontend never calls an undefined
// function; each is replaced by a real implementation over time.

import "stzbHelper/global"

func notImplemented(name string) string {
	return global.Response{Message: "功能未实现: " + name}.Error()
}

// --- environment / capture ---

// --- in-memory packet / chat buffers ---

// --- tasks ---

// --- snapshots kept in memory ---

// --- game reference data ---

// --- book data ---
