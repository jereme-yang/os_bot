package utils

// Helper to check if user is in queue
func Contains(queue []string, userID string) bool {
    for _, id := range queue {
        if id == userID {
            return true
        }
    }
    return false
}

// Helper to remove user from queue
func Remove(queue []string, userID string) []string {
    newQueue := []string{}
    for _, id := range queue {
        if id != userID {
            newQueue = append(newQueue, id)
        }
    }
    return newQueue
}