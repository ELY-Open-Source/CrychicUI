package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/social"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var socialEntries2 = []Entry{
	{ID: 1209, Name: "Repost", Category: "social", Summary: "Repost and quote menu; cue Pop.", Demo: demoSocialRepost},
	{ID: 1210, Name: "Bookmark", Category: "social", Summary: "Saved toggle; cue Toggle.", Demo: demoSocialBookmark},
	{ID: 1211, Name: "Community", Category: "social", Summary: "Community card with join; cue Toggle.", Demo: demoSocialCommunity},
	{ID: 1212, Name: "GroupCard", Category: "social", Summary: "Group with members and privacy.", Demo: demoSocialGroupCard},
	{ID: 1213, Name: "Invite", Category: "social", Summary: "Invite link and contacts; cue Pop.", Demo: demoSocialInvite},
	{ID: 1214, Name: "Ranking", Category: "social", Summary: "Weekly leaderboard.", Demo: demoSocialRanking},
	{ID: 1215, Name: "Review", Category: "social", Summary: "Star review with photos.", Demo: demoSocialReview},
	{ID: 1216, Name: "Testimonial", Category: "social", Summary: "Quote, name, role.", Demo: demoSocialTestimonial},
	{ID: 1217, Name: "Question", Category: "social", Summary: "Question with votes and answers; cue Tick.", Demo: demoSocialQuestion},
	{ID: 1218, Name: "VoteArrows", Category: "social", Summary: "Up, score, down; cue Tick.", Demo: demoSocialVoteArrows},
	{ID: 1219, Name: "NotificationsFeed", Category: "social", Summary: "Likes and follows grouped.", Demo: demoSocialNotificationsFeed},
	{ID: 1220, Name: "ProfileComplete", Category: "social", Summary: "Steps to finish a profile.", Demo: demoSocialProfileComplete},
	{ID: 1221, Name: "Verified", Category: "social", Summary: "Check badge with tooltip.", Demo: demoSocialVerified},
	{ID: 1222, Name: "SocialLinks", Category: "social", Summary: "Icon links row; cue Tap.", Demo: demoSocialLinks},
	{ID: 1223, Name: "Live", Category: "social", Summary: "Live stream card with viewers.", Demo: demoSocialLive},
	{ID: 1224, Name: "Gift", Category: "social", Summary: "Send a gift with counts; cue Pop.", Demo: demoSocialGift},
	{ID: 1225, Name: "ShareCount", Category: "social", Summary: "Share count that rolls.", Demo: demoSocialShareCount},
}

func init() { register(socialEntries2...) }

func demoSocialRepost(log func(string)) {
	action := ui.NewSignal("")
	ui.Column().Style(s.Width(360)).Children(func() {
		social.Repost(action, social.RepostOptions{}).OnChange(func() {
			log("action " + action.Peek())
		})
	})
}

func demoSocialBookmark(log func(string)) {
	saved := ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		social.Bookmark(saved, social.BookmarkOptions{}).OnChange(func() {
			log("saved " + fmt.Sprint(saved.Peek()))
		})
	})
}

func demoSocialCommunity(log func(string)) {
	joined := ui.NewSignal(false)
	community := social.CommunityData{ID: "potters", Name: "Studio Potters", Icon: "flame", Members: 18342, Cover: productShots()[1],
		Description: "Glaze recipes, kiln logs and weekly critiques from people who throw every day.",
		Faces:       []string{"Priya Nair", "Jonas Berg", "Sofia Rossi", "Daniel Okafor"}}
	ui.Column().Style(s.Width(400)).Children(func() {
		social.Community(func() social.CommunityData { return community }, joined, social.CommunityOptions{}).OnChange(func() {
			log("joined " + fmt.Sprint(joined.Peek()))
		})
	})
}

func demoSocialGroupCard(log func(string)) {
	groups := []social.GroupData{
		{ID: "glaze", Name: "Glaze Chemistry Club", Privacy: "Public", Icon: "flask-conical", Members: 4210,
			Faces: []string{"Priya Nair", "Maya Chen", "Lucas Martin", "Jonas Berg"}},
		{ID: "kiln", Name: "Kiln & Co. team", Privacy: "Private", Private: true, Icon: "lock", Members: 12,
			Faces: []string{"Maya Chen", "Daniel Okafor", "Sofia Rossi"}},
		{ID: "wood", Name: "Oak and Brass Makers", Privacy: "Public", Icon: "hammer", Members: 987,
			Faces: []string{"Lucas Martin", "Jonas Berg"}},
	}
	ui.Column().BaseStyle(s.Gap(10)).Style(s.Width(440)).Children(func() {
		for _, group := range groups {
			social.GroupCard(func() social.GroupData { return group }, social.GroupCardOptions{})
		}
	})
}

func demoSocialInvite(log func(string)) {
	invited := ui.NewSignalFunc(map[string]bool{"jonas": true}, nil)
	ui.Column().Style(s.Width(420)).Children(func() {
		link := func() string { return "https://kiln.co/join/spring-drop" }
		social.Invite(link, studio()[1:6], invited, social.InviteOptions{OnCopy: func() { log("copied link") }}).
			OnChange(func() { log("invited " + fmt.Sprint(followed(invited.Peek()))) })
	})
}

func demoSocialRanking(log func(string)) {
	u := studio()
	rows := []social.RankedUser{{User: u[2], Score: 2480}, {User: u[0], Score: 2215}, {User: u[3], Score: 1830},
		{User: u[5], Score: 1204}, {User: u[1], Score: 960}}
	ui.Column().Style(s.Width(420)).Children(func() { social.Ranking(rows, social.RankingOptions{}) })
}

func demoSocialReview(log func(string)) {
	p := productShots()
	review := social.ReviewData{ID: "r1", Author: studio()[4], Rating: 4, Time: "3d", Title: "Gorgeous glaze, a little heavy",
		Text:   "The speckled oat finish looks even better in person and the handle is comfortable. It is heavier than I expected for daily coffee.",
		Photos: []ui.ImageSource{p[1], p[5], p[3], p[4], p[0]}}
	ui.Column().Style(s.Width(440)).Children(func() { social.Review(review) })
}

func demoSocialTestimonial(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		social.Testimonial("Kiln & Co. made our studio feel like a real brand. The lamp sold out in four hours.",
			"Jonas Berg", "Founder, Berg Furniture")
	})
}

func demoSocialQuestion(log func(string)) {
	question := ui.NewSignalFunc(social.QuestionData{ID: "q1", Votes: 41, Answers: 6, Tags: []string{"glaze", "firing", "stoneware"},
		Title: "Why does my speckled glaze crawl on the rim?",
		Body:  "Cone 6 oxidation, two coats dipped. The rim pulls back into beads after the glaze firing."}, nil)
	vote := ui.NewSignal(0)
	ui.Column().Style(s.Width(460)).Children(func() {
		social.Question(question, vote, social.QuestionOptions{}).OnChange(func() {
			log("votes " + fmt.Sprint(question.Peek().Votes))
		})
	})
}

func demoSocialVoteArrows(log func(string)) {
	score, vote := ui.NewSignal(1284), ui.NewSignal(0)
	ui.Column().Style(s.Width(320)).Children(func() {
		social.VoteArrows(score, vote, social.VoteArrowsOptions{}).OnChange(func() {
			log("score " + fmt.Sprint(score.Peek()))
		})
	})
}

func demoSocialNotificationsFeed(log func(string)) {
	notices := []social.SocialNotification{
		{ID: "n1", Kind: "like", Time: "2m", Actors: []string{"Priya Nair", "Daniel Okafor", "Sofia Rossi", "Jonas Berg"}},
		{ID: "n2", Kind: "like", Time: "1h", Actors: []string{"Lucas Martin"}},
		{ID: "n3", Kind: "follow", Time: "3h", Actors: []string{"Sofia Rossi", "Jonas Berg"}},
		{ID: "n4", Kind: "follow", Time: "1d", Actors: []string{"Daniel Okafor"}},
	}
	ui.Column().Style(s.Width(440)).Children(func() { social.NotificationsFeed(notices, social.NotificationsFeedOptions{}) })
}

func demoSocialProfileComplete(log func(string)) {
	steps := []social.ProfileStep{
		{ID: "photo", Title: "Add a profile photo", Done: true},
		{ID: "bio", Title: "Write a short bio", Done: true},
		{ID: "links", Title: "Link your shop and portfolio", Done: true},
		{ID: "post", Title: "Share your first post"},
		{ID: "follow", Title: "Follow five makers"},
	}
	ui.Column().Style(s.Width(420)).Children(func() { social.ProfileComplete(steps, social.ProfileCompleteOptions{}) })
}

func demoSocialVerified(log func(string)) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Style(s.Width(320)).Children(func() {
		ui.Text("Maya Chen").Style(s.FontWeight(s.Bold))
		social.Verified("Verified: Maya Chen", social.VerifiedOptions{})
	})
}

func demoSocialLinks(log func(string)) {
	opened := ui.NewSignal("")
	links := []social.SocialLink{
		{ID: "site", Name: "Website", Icon: "globe", URL: "https://kiln.co"},
		{ID: "photos", Name: "Photos", Icon: "camera", URL: "https://photos.kiln.co"},
		{ID: "videos", Name: "Videos", Icon: "play", URL: "https://video.kiln.co"},
		{ID: "journal", Name: "Journal", Icon: "rss", URL: "https://kiln.co/journal"},
		{ID: "mail", Name: "Email", Icon: "mail", URL: "mailto:studio@kiln.co"},
	}
	ui.Column().Style(s.Width(360)).Children(func() {
		social.SocialLinks(links, opened).OnChange(func() {
			log("opened " + opened.Peek())
		})
	})
}

func demoSocialLive(log func(string)) {
	live := social.LiveData{ID: "l1", Title: "Throwing the spring mugs, live from the studio", Streamer: "Priya Nair", Viewers: 1204,
		Cover: productShots()[1]}
	ui.Column().Style(s.Width(420)).Children(func() { social.Live(func() social.LiveData { return live }, social.LiveOptions{}) })
}

func demoSocialGift(log func(string)) {
	gifts := ui.NewSignalFunc([]social.GiftData{
		{ID: "heart", Name: "Heart", Icon: "heart", Count: 128},
		{ID: "coffee", Name: "Coffee", Icon: "coffee", Count: 42},
		{ID: "flower", Name: "Flower", Icon: "flower", Count: 17},
		{ID: "gem", Name: "Gem", Icon: "gem", Count: 4},
		{ID: "rocket", Name: "Rocket", Icon: "rocket", Count: 2},
		{ID: "cake", Name: "Cake", Icon: "cake", Count: 9},
	}, nil)
	selected := ui.NewSignal("")
	ui.Column().Style(s.Width(420)).Children(func() {
		social.Gift(gifts, selected, social.GiftOptions{}).OnChange(func() {
			for _, g := range gifts.Peek() {
				if g.ID == selected.Peek() {
					log(fmt.Sprintf("%s %d", g.ID, g.Count))
				}
			}
		})
	})
}

func demoSocialShareCount(log func(string)) {
	ui.Column().BaseStyle(s.Gap(10)).Style(s.Width(320)).Children(func() {
		social.ShareCount(fixed(3214), social.ShareCountOptions{})
		social.ShareCount(fixed(1), social.ShareCountOptions{})
	})
}
