package utils

import (
	"fmt"
	"regexp"

	"github.com/bwmarrin/discordgo"
)
// Reassigns numbers in nicknames for all users in the queue
func ReassignNicknames(s *discordgo.Session, guildID string, queue []string) {
    for i, userID := range queue {
        member, err := s.GuildMember(guildID, userID)
        if err != nil {
            continue
        }
        origNick := member.Nick
        if origNick == "" {
            origNick = member.User.Username
        }
        re := regexp.MustCompile(`^\d+\s+`)
        origNick = re.ReplaceAllString(origNick, "")
        newNick := fmt.Sprintf("%d %s", i+1, origNick)
        s.GuildMemberNickname(guildID, userID, newNick)
    }
}

// Removes the queue number from the user's nickname
func RemoveQueueNumber(s *discordgo.Session, guildID, userID string) {
    member, err := s.GuildMember(guildID, userID)
    if err != nil {
        return
    }
    origNick := member.Nick
    if origNick == "" {
        origNick = member.User.Username
    }
    re := regexp.MustCompile(`^\d+\s+`)
    newNick := re.ReplaceAllString(origNick, "")
    s.GuildMemberNickname(guildID, userID, newNick)
}