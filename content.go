package main

import (
	"embed"

	"website/pages"
)

//go:embed slides/*.html
var embeddedSlides embed.FS

const facebookURL = "https://www.facebook.com/profile.php?id=61580536562505"

var lessons = []pages.Lesson{
	{Number: 1, Slug: "01-what-is-a-model", When: "Fall", Title: "What Is a Model?"},
	{Number: 2, Slug: "02-prompting-and-context", When: "Fall", Title: "Talk to Your AI Like a Game Designer"},
	{Number: 3, Slug: "03-how-models-learn", When: "Fall", Title: "How a Model Learns"},
	{Number: 4, Slug: "04-enemy-brains", When: "Fall", Title: "Enemy Brains"},
	{Bonus: true, Slug: "bonus-ai-usage-limits", When: "Fall", Title: "Own Your AI Usage: Tokens, Cache & Limits"},
	{Bonus: true, Slug: "bonus-worktrees-parallel-chats", When: "Fall", Title: "Build 3× Faster with Worktrees & Multiple Chats"},
	{Bonus: true, Slug: "bonus-plan-before-you-code", When: "Fall", Title: "Interview Me First: Plan Before You Code"},
	{Bonus: true, Slug: "bonus-research-best-practices", When: "Fall", Title: "Search First, Build Second: Research Best Practices"},
	{Bonus: true, Slug: "bonus-debug-like-a-detective", When: "Fall", Title: "Stop Saying \"It's Broken!\": Debug Like a Detective"},
	{Bonus: true, Slug: "bonus-verify-and-review", When: "Fall", Title: "Don't Trust \"All Done!\": Verify & Review"},
	{Bonus: true, Slug: "bonus-git-save-points", When: "Fall", Title: "Video Game Save Points: Git Checkpoints & Rewinds"},
	{Bonus: true, Slug: "bonus-project-rulebook", When: "Fall", Title: "Give Your AI a Rulebook: GAME.md & AGENTS.md"},
	{Bonus: true, Slug: "bonus-ai-as-your-coach", When: "Fall", Title: "AI as Your Coach: Learn While You Build"},
	{Number: 5, Slug: "05-agents", When: "Winter", Title: "How Your AI Agent Actually Works"},
	{Number: 6, Slug: "06-write-your-own-skill", When: "Winter", Title: "Write Your Own Skill"},
	{Number: 7, Slug: "07-game-feel", When: "Winter", Title: "Game Feel"},
	{Number: 8, Slug: "08-ai-art-for-games", When: "Winter", Title: "AI Art for Your Game"},
	{Number: 9, Slug: "09-3d-with-blender", When: "Winter", Title: "3D Models with Blender and AI"},
	{Number: 10, Slug: "10-ai-that-learns-to-play", When: "Winter", Title: "AI That Learns to Play"},
	{Number: 11, Slug: "11-neural-networks", When: "Winter", Title: "Inside the Brain: Neural Networks"},
	{Number: 12, Slug: "12-procedural-worlds-and-npcs", When: "Winter", Title: "Endless Worlds and Talking NPCs"},
	{Number: 13, Slug: "13-ship-it", When: "Winter", Title: "Ship It"},
}

var games = []pages.Game{
	{Slug: "brick-breaker-plus", Title: "Brick Breaker Plus", Description: "Eight levels, a boss, power-ups and mouse control. Built by AI with OpenCode, then improved with three follow-up requests."},
}
