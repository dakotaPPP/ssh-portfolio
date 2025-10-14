# SSH Portfolio

A terminal-based portfolio accessible via SSH, built with Go and the Charm ecosystem.

## Features

- **SSH Access**: Connect via `ssh yourdomain.com` to view the portfolio
- **TUI Interface**: Clean, terminal-based user interface with navigation
- **Project Showcase**: Browse through projects with detailed descriptions
- **Resume Display**: View resume content in a formatted terminal view
- **Contact Information**: Easy access to contact details and social links
- **Responsive Design**: Adapts to different terminal sizes

## Technology Stack

- **Go**: Backend language
- **Bubble Tea**: TUI framework for the interface
- **Lip Gloss**: Styling library for terminal UI
- **Wish**: SSH server implementation
- **Docker**: Containerization
- **Fly.io**: Cloud deployment platform

## Local Development

### Prerequisites

- Go 1.21 or later
- Docker (optional)

### Running Locally

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd ssh-portfolio
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Run the server:
   ```bash
   go run main.go
   ```

4. Connect via SSH:
   ```bash
   ssh localhost -p 2222
   ```

### Docker Development

1. Build the Docker image:
   ```bash
   docker build -t ssh-portfolio .
   ```

2. Run the container:
   ```bash
   docker run -p 2222:22 ssh-portfolio
   ```

3. Connect via SSH:
   ```bash
   ssh localhost -p 2222
   ```

## Deployment to Fly.io

### Prerequisites

- Fly.io CLI installed (`flyctl`)
- Fly.io account

### Deployment Steps

1. Login to Fly.io:
   ```bash
   flyctl auth login
   ```

2. Create the app:
   ```bash
   flyctl apps create ssh-portfolio
   ```

3. Create a persistent volume for SSH keys:
   ```bash
   flyctl volumes create ssh_keys --region dfw --size 1
   ```

4. Deploy the application:
   ```bash
   flyctl deploy
   ```

5. Connect to your deployed portfolio:
   ```bash
   ssh ssh-portfolio.fly.dev
   ```

## Navigation

Once connected via SSH, use these commands to navigate:

- `h` - Home page
- `p` - Projects list
- `a` - About/Resume
- `c` - Contact information
- `q` - Quit
- `Tab` - Cycle through pages
- `Esc` - Return to home
- Arrow keys - Navigate lists
- `Enter` - Select items

## Customization

### Adding Projects

Edit `data/projects.json` to add or modify projects:

```json
{
  "id": "project-id",
  "title": "Project Title",
  "shortDesc": "Brief description",
  "tech": ["Go", "Docker", "SSH"],
  "links": {
    "github": "https://github.com/username/repo",
    "website": "https://example.com"
  },
  "details": "Detailed project description..."
}
```

### Updating Resume

Edit `data/about.txt` with your resume content in Markdown format.

### Styling

Modify `internal/ui/styles/theme.go` to customize colors and styling.

## Security Notes

- The SSH server runs without authentication (read-only portfolio)
- Host keys are generated automatically on first run
- Consider adding authentication for production use

## License

MIT License - see LICENSE file for details.
