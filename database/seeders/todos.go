package seeders

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/models"
)

// sampleTodos covers a spread of topics, phrased so that many of them share
// a meaning but no words with a likely query ("car" vs "auto", "vet" vs
// "dog"), which is what tells semantic search apart from text search.
// Every fifth one starts out completed.
var sampleTodos = []string{
	// Car
	"Get the oil changed",
	"Rotate the tires before winter",
	"Book the annual vehicle inspection",
	"Renew the car insurance policy",
	"Fill up the tank before the road trip",
	"Fix the rattle in the dashboard",
	"Replace the windshield wipers",
	"Take the sedan through the car wash",
	"Auto naar de garage brengen voor de APK",
	"Winterbanden laten monteren",
	"Parkeervergunning verlengen",
	"Check the brake pads, they squeak",

	// House and chores
	"Vacuum the living room",
	"Mop the kitchen floor",
	"Clean the bathroom grout",
	"Descale the kettle",
	"Empty the dishwasher",
	"Take out the recycling on Tuesday",
	"Fix the leaking faucet in the bathroom",
	"Replace the broken light bulb in the hallway",
	"Call a plumber about the clogged drain",
	"Bleed the radiators",
	"Paint the bedroom ceiling",
	"Assemble the new bookshelf",
	"Ramen lappen",
	"Stofzuigen boven",
	"Was ophangen",
	"Dakgoot schoonmaken",

	// Groceries and cooking
	"Buy milk, eggs and bread",
	"Pick up bananas and apples",
	"Restock coffee beans",
	"Order groceries for the week",
	"Try the new lasagna recipe",
	"Bake sourdough on Sunday",
	"Meal prep lunches for the week",
	"Defrost the chicken for dinner",
	"Boodschappen doen bij de Albert Heijn",
	"Pindakaas en hagelslag kopen",
	"Soep maken van de overgebleven groenten",

	// Health
	"Schedule a dentist appointment",
	"Pick up the prescription at the pharmacy",
	"Book a checkup with the GP",
	"Get the flu shot",
	"Renew the gym membership",
	"Go for a 5k run",
	"Stretch for 15 minutes every morning",
	"Drink more water",
	"Make an appointment with the optometrist",
	"Huisarts bellen over de uitslag",
	"Fysiotherapie afspraak inplannen",

	// Money and admin
	"Pay the electricity bill",
	"File the tax return",
	"Cancel the unused streaming subscription",
	"Set up an automatic transfer to savings",
	"Review last month's budget",
	"Dispute the double charge on the credit card",
	"Send the invoice to the client",
	"Renew the passport",
	"Update the home address at the bank",
	"Belastingaangifte indienen",
	"Zorgverzekering vergelijken",
	"Huur overmaken",

	// Work
	"Prepare slides for Monday's standup",
	"Reply to the recruiter",
	"Review the pull request from Sam",
	"Write the quarterly report",
	"Schedule a one-on-one with the manager",
	"Update the project roadmap",
	"Fix the flaky integration test",
	"Migrate the database to the new server",
	"Write documentation for the API",
	"Book a meeting room for the workshop",
	"Ask for feedback on the design proposal",
	"Clean up old branches in the repository",
	"Upgrade the dependencies",
	"Plan the team offsite",

	// Travel
	"Book flights to Lisbon",
	"Reserve a hotel in Rome",
	"Check passport expiry date before the trip",
	"Buy travel insurance",
	"Pack the suitcase",
	"Exchange euros for dollars",
	"Find a pet sitter for the holiday",
	"Print the boarding passes",
	"Treinkaartjes naar Parijs boeken",
	"Camping reserveren in de Ardennen",
	"Renew the international driving permit",

	// Pets
	"Take the dog to the vet",
	"Buy cat litter",
	"Order more kibble",
	"Walk the puppy after work",
	"Book a grooming appointment for the poodle",
	"Clean the fish tank",
	"Give the cat its worming tablet",
	"Hond uitlaten",
	"Kattenvoer bestellen",

	// Garden
	"Mow the lawn",
	"Water the tomatoes",
	"Trim the hedge",
	"Plant tulip bulbs for spring",
	"Rake the leaves",
	"Repair the garden fence",
	"Buy compost and potting soil",
	"Onkruid wieden",
	"Moestuin bemesten",

	// Family and social
	"Buy a birthday present for mom",
	"Call grandma",
	"Plan the anniversary dinner",
	"Send thank-you cards",
	"RSVP to the wedding",
	"Pick up the kids from football practice",
	"Sign the school permission slip",
	"Help with the math homework",
	"Organize a game night with friends",
	"Verjaardagskaart sturen naar oma",
	"Cadeau kopen voor de verjaardag van Lisa",
	"Ouderavond op school bijwonen",

	// Tech
	"Back up the laptop",
	"Update the phone's operating system",
	"Reset the Wi-Fi router",
	"Replace the cracked phone screen",
	"Change the email password",
	"Set up two-factor authentication",
	"Sort the photo library",
	"Buy a new HDMI cable",
	"Printer inkt bestellen",
	"Oude laptop wissen en verkopen",

	// Learning and hobbies
	"Practice Spanish on Duolingo",
	"Finish reading the novel",
	"Return the library books",
	"Sign up for the pottery class",
	"Learn three new chords on the guitar",
	"Watch the documentary about volcanoes",
	"Repair the bicycle's flat tire",
	"Fiets naar de fietsenmaker brengen",
	"Puzzel van 1000 stukjes afmaken",
	"Tekencursus uitzoeken",
}

// todos inserts the sample todos in one statement and then embeds them all at
// once, rather than once per row. On SQLite, which can't store vectors, it
// only inserts them.
func todos(ctx context.Context) error {
	start := time.Now().Add(-time.Duration(len(sampleTodos)) * time.Hour)
	rows := make([]db.Values, len(sampleTodos))
	for i, title := range sampleTodos {
		at := start.Add(time.Duration(i) * time.Hour)
		rows[i] = db.Values{
			"title":      title,
			"completed":  i%5 == 4,
			"created_at": at,
			"updated_at": at,
		}
	}

	if err := db.Table("todos").Insert(ctx, rows...); err != nil {
		return err
	}

	if db.From(ctx).Dialect() == db.SQLite {
		return nil
	}

	// The embedding model may not be up yet, such as on a first Docker start
	// while it downloads: the todos are still seeded, and embedded later (by
	// EMBED_ON_START, or `search:import Todo`).
	if err := search.Sync(ctx, model.Query[models.Todo]().WhereIn("title", sampleTodos)); err != nil {
		slog.WarnContext(ctx, "seeded the todos without embeddings", "error", err)
	}

	return nil
}
