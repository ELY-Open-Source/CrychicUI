package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/social"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var socialEntries = []Entry{
	{ID: 1191, Name: "Post", Category: "social", Summary: "Author, text, media, actions.", Demo: demoPost},
	{ID: 1192, Name: "Feed", Category: "social", Summary: "Posts with new pill; cue Notify.", Demo: demoSocialFeed},
	{ID: 1193, Name: "PostComposer", Category: "social", Summary: "Text with count and media; cue Send.", Demo: demoPostComposer},
	{ID: 1194, Name: "PostActions", Category: "social", Summary: "Like, comment, share, save; cue Pop.", Demo: demoPostActions},
	{ID: 1195, Name: "CommentThread", Category: "social", Summary: "Nested comments with reply; cue Send.", Demo: demoCommentThread},
	{ID: 1196, Name: "ProfileHeader", Category: "social", Summary: "Cover, avatar, name, bio, follow; cue Toggle.", Demo: demoProfileHeader},
	{ID: 1197, Name: "ProfileStats", Category: "social", Summary: "Posts, followers, following; roll.", Demo: demoProfileStats},
	{ID: 1198, Name: "WhoToFollow", Category: "social", Summary: "Suggestions with follow; cue Toggle.", Demo: demoWhoToFollow},
	{ID: 1199, Name: "StoryRing", Category: "social", Summary: "Avatars with rings for unseen stories; cue Open.", Demo: demoStoryRing},
	{ID: 1200, Name: "Hashtag", Category: "social", Summary: "Tag chip with count; cue Tap.", Demo: demoHashtag},
	{ID: 1201, Name: "Trending", Category: "social", Summary: "Trending topics ranked.", Demo: demoTrending},
	{ID: 1202, Name: "PollPost", Category: "social", Summary: "Poll with votes and time left; cue Select.", Demo: demoPollPost},
	{ID: 1203, Name: "MediaPost", Category: "social", Summary: "Image grid of up to four.", Demo: demoMediaPost},
	{ID: 1204, Name: "Mentions", Category: "social", Summary: "\"@\" suggestions while typing; cue Select.", Demo: demoMentions},
	{ID: 1205, Name: "UserCard", Category: "social", Summary: "Hover card of a user; cue Toggle.", Demo: demoUserCard},
	{ID: 1206, Name: "Followers", Category: "social", Summary: "List with follow back; cue Toggle.", Demo: demoFollowers},
	{ID: 1207, Name: "ProfileBadges", Category: "social", Summary: "Badges earned.", Demo: demoProfileBadges},
	{ID: 1208, Name: "ReactionBar", Category: "social", Summary: "Several reactions with counts; cue Pop.", Demo: demoReactionBar},
}

func init() { register(socialEntries...) }

// fixed is a count that stays.
func fixed(n int) func() int { return func() int { return n } }

// studio is the ceramics studio cast the 1191–1208 demos share.
func studio() []social.User {
	return []social.User{
		{ID: "maya", Name: "Maya Chen", Handle: "@mayachen", Bio: "Product designer at Kiln & Co. Lamps, mugs and slow mornings.", Cover: photos()[0]},
		{ID: "daniel", Name: "Daniel Okafor", Handle: "@dokafor", Bio: "Still-life photographer in Portland."},
		{ID: "priya", Name: "Priya Nair", Handle: "@priyanair", Bio: "Ceramicist. Glazes, kilns, test tiles."},
		{ID: "lucas", Name: "Lucas Martin", Handle: "@lucasm", Bio: "Industrial designer working in brass and oak."},
		{ID: "sofia", Name: "Sofia Rossi", Handle: "@sofiarossi", Bio: "Art director. Color, light and print.", Cover: photos()[1]},
		{ID: "jonas", Name: "Jonas Berg", Handle: "@jonasberg", Bio: "Furniture maker from Malmö."},
	}
}

func studioPosts() []social.PostData {
	p, u := productShots(), studio()
	return []social.PostData{
		{ID: "p1", Author: u[0], Time: "2h", Media: p[0], Likes: 214, Comments: 18, Shares: 9,
			Text: "The brass desk lamp is finally out of the studio. Six months of prototypes, one very patient photographer."},
		{ID: "p2", Author: u[2], Time: "5h", Media: p[1], Likes: 96, Comments: 7, Shares: 3,
			Text: "New glaze test: speckled oat over terracotta. Two more firings before it goes on the mugs."},
		{ID: "p3", Author: u[3], Time: "1d", Likes: 41, Comments: 5, Shares: 1,
			Text: "Reminder: the oak tray drop opens Thursday at 10:00. Only 40 pieces this run."},
	}
}

func demoPost(log func(string)) {
	state := ui.NewSignal(social.PostState{})
	ui.Column().Style(s.Width(460)).Children(func() {
		social.Post(studioPosts()[0], state, social.PostOptions{}).OnChange(func() {
			log(fmt.Sprintf("liked %v saved %v action %s", state.Peek().Liked, state.Peek().Saved, state.Peek().Action))
		})
	})
}

func demoSocialFeed(log func(string)) {
	fresh := ui.NewSignal(true)
	ui.Column().Style(s.Width(460)).Children(func() {
		social.Feed(studioPosts(), fresh, social.FeedOptions{}).OnChange(func() {
			log("fresh " + fmt.Sprint(fresh.Peek()))
		})
	})
}

func demoPostComposer(log func(string)) {
	draft := ui.NewSignal("Kiln day. Twelve mugs in, fingers crossed for the oat glaze.")
	added := ui.NewSignal(false)
	ui.Column().Style(s.Width(460)).Children(func() {
		sent := false
		social.PostComposer(draft, func() ui.ImageSource { return productShots()[1] }, added, func() {
			sent = true
			log("sent")
		}, social.PostComposerOptions{}).OnChange(func() {
			if !sent {
				log(fmt.Sprintf("runes %d media %v", len([]rune(draft.Peek())), added.Peek()))
			}
			sent = false
		})
	})
}

func demoPostActions(log func(string)) {
	state := ui.NewSignal(social.PostState{Saved: true})
	ui.Column().Style(s.Width(420)).Children(func() {
		social.PostActions(state, social.PostActionsOptions{}).OnChange(func() {
			log(fmt.Sprintf("liked %v saved %v action %s", state.Peek().Liked, state.Peek().Saved, state.Peek().Action))
		})
	})
}

func demoCommentThread(log func(string)) {
	draft := ui.NewSignal("Thursday works. I'll bring the test tiles.")
	u := studio()
	comments := []social.Comment{
		{ID: "c1", Author: u[1], Time: "1h", Text: "That shade reads so well on camera. Can we reshoot it in morning light?",
			Replies: []social.Comment{{ID: "c2", Author: u[0], Time: "48m", Text: "Yes, Thursday before the drop?"}}},
		{ID: "c3", Author: u[4], Time: "20m", Text: "Love the arm. The cable could be cloth-wrapped in a darker tone."},
	}
	ui.Column().Style(s.Width(460)).Children(func() {
		sent := false
		social.CommentThread(comments, draft, func() {
			sent = true
			log("replied")
		}, social.CommentThreadOptions{}).OnChange(func() {
			if !sent {
				log("runes " + fmt.Sprint(len([]rune(draft.Peek()))))
			}
			sent = false
		})
	})
}

func demoProfileHeader(log func(string)) {
	following := ui.NewSignal(false)
	ui.Column().Style(s.Width(460)).Children(func() {
		social.ProfileHeader(studio()[0], following, social.ProfileHeaderOptions{}).OnChange(func() {
			log("following " + fmt.Sprint(following.Peek()))
		})
	})
}

func demoProfileStats(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() { social.ProfileStats(fixed(128), fixed(12480), fixed(342), social.ProfileStatsOptions{}) })
}

// followed counts the true entries in a follow map.
func followed(m map[string]bool) int {
	n := 0
	for _, on := range m {
		if on {
			n++
		}
	}
	return n
}

func demoWhoToFollow(log func(string)) {
	following := ui.NewSignalFunc(map[string]bool{"lucas": true}, nil)
	ui.Column().Style(s.Width(400)).Children(func() {
		social.WhoToFollow(studio()[2:5], following, social.WhoToFollowOptions{}).OnChange(func() {
			log("following " + fmt.Sprint(followed(following.Peek())))
		})
	})
}

func demoStoryRing(log func(string)) {
	opened := ui.NewSignal("")
	u := studio()
	stories := []social.Story{{ID: "s1", User: u[0]}, {ID: "s2", User: u[1]}, {ID: "s3", User: u[2]}, {ID: "s4", User: u[3], Seen: true},
		{ID: "s5", User: u[4], Seen: true}, {ID: "s6", User: u[5], Seen: true}}
	ui.Column().Style(s.Width(440)).Children(func() {
		social.StoryRing(stories, opened).OnChange(func() {
			log("opened " + opened.Peek())
		})
	})
}

func demoHashtag(log func(string)) {
	opened := ui.NewSignal(false)
	ui.Column().BaseStyle(s.Gap(8)).Style(s.Width(360)).Children(func() {
		social.Hashtag("#ceramics", fixed(12480), opened, social.HashtagOptions{}).OnChange(func() {
			log("opened " + fmt.Sprint(opened.Peek()))
		})
	})
}

func demoTrending(log func(string)) {
	topics := []social.Topic{
		{ID: "ceramics", Tag: "#ceramics", Category: "Craft", Posts: 12480},
		{ID: "studiolife", Tag: "#studiolife", Category: "Design", Posts: 8231},
		{ID: "glazetest", Tag: "#glazetest", Category: "Craft", Posts: 3914},
		{ID: "brassandoak", Tag: "#brassandoak", Category: "Interiors", Posts: 1206},
		{ID: "productshoot", Tag: "#productshoot", Category: "Photography", Posts: 987},
	}
	ui.Column().Style(s.Width(380)).Children(func() { social.Trending(topics, social.TrendingOptions{}) })
}

func demoPollPost(log func(string)) {
	choices := ui.NewSignalFunc([]social.PollChoice{{ID: "oat", Text: "Speckled oat", Votes: 412}, {ID: "sea", Text: "Deep sea blue", Votes: 268}, {ID: "charcoal", Text: "Matte charcoal", Votes: 155}}, nil)
	voted := ui.NewSignal("")
	ends := ui.Current().Now().Add(18 * time.Hour)
	ui.Column().Style(s.Width(420)).Children(func() {
		social.PollPost("Which glaze should the spring mugs get?", choices, ends, voted, social.PollPostOptions{}).OnChange(func() {
			log("voted " + voted.Peek())
		})
	})
}

func demoMediaPost(log func(string)) {
	p := productShots()
	ui.Column().Style(s.Width(440)).Children(func() { social.MediaPost([]ui.ImageSource{p[1], p[5], p[3], p[4]}) })
}

func demoMentions(log func(string)) {
	text := ui.NewSignal("Loved the shoot, thanks @d")
	selected := ui.NewSignal("")
	ui.Column().Style(s.Width(420)).Children(func() {
		social.Mentions(text, studio(), selected, social.MentionsOptions{}).OnChange(func() {
			log(fmt.Sprintf("selected %s runes %d", selected.Peek(), len([]rune(text.Peek()))))
		})
	})
}

func demoUserCard(log func(string)) {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Width(360)).Children(func() {
		social.UserCard(studio()[4], open).OnChange(func() {
			log("open " + fmt.Sprint(open.Peek()))
		})
	})
}

func demoFollowers(log func(string)) {
	following := ui.NewSignalFunc(map[string]bool{"daniel": true}, nil)
	ui.Column().Style(s.Width(420)).Children(func() {
		social.Followers(studio()[1:5], following, social.FollowersOptions{}).OnChange(func() {
			log("following " + fmt.Sprint(followed(following.Peek())))
		})
	})
}

func demoProfileBadges(log func(string)) {
	badges := []social.Badge{
		{ID: "maker", Name: "Top maker", Icon: "award", Detail: "March 2026"},
		{ID: "streak", Name: "100-day streak", Icon: "flame", Detail: "Daily posts"},
		{ID: "early", Name: "Early member", Icon: "sparkles", Detail: "Since 2021"},
		{ID: "collab", Name: "Collaborator", Icon: "users", Detail: "12 shared drops"},
		{ID: "shoot", Name: "Featured", Icon: "star", Detail: "Editor's pick"},
		{ID: "mentor", Name: "Mentor", Icon: "medal", Detail: "8 apprentices"},
	}
	ui.Column().Style(s.Width(420)).Children(func() { social.ProfileBadges(badges) })
}

func demoReactionBar(log func(string)) {
	reactions := ui.NewSignalFunc([]social.Reaction{
		{ID: "love", Name: "Love", Icon: "heart", Count: 24},
		{ID: "fire", Name: "Fire", Icon: "flame", Count: 11, Active: true},
		{ID: "clap", Name: "Applause", Icon: "party-popper", Count: 7},
		{ID: "idea", Name: "Insightful", Icon: "sparkles", Count: 3},
		{ID: "laugh", Name: "Funny", Icon: "laugh", Count: 2},
	}, nil)
	ui.Column().Style(s.Width(400)).Children(func() {
		social.ReactionBar(reactions).OnChange(func() {
			var parts []string
			for _, r := range reactions.Peek() {
				parts = append(parts, fmt.Sprintf("%s %d %v", r.ID, r.Count, r.Active))
			}
			log(strings.Join(parts, ", "))
		})
	})
}
