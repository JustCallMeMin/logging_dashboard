# Installing AI DevKit to Multiple Projects

There are 4 methods to use AI DevKit across multiple projects:

## Method 1: Installation Script (Recommended)

### Setup (One-time)

1. **Clone/Copy DevKit to a central location**:
```bash
# Example: Store in your dev tools directory
mkdir -p ~/dev-tools/ai-devkit-go
cp -r /path/to/personal_blog/.ai-devkit/* ~/dev-tools/ai-devkit-go/
```

2. **Install to any project**:
```bash
# From the central DevKit location
cd ~/dev-tools/ai-devkit-go
./init-devkit.sh /path/to/new-project
```

### Using the Script

```bash
# Install to current directory
./init-devkit.sh .

# Install to specific project
./init-devkit.sh /path/to/my-go-project

# From remote location (if DevKit is in git repo)
curl -sSL https://raw.githubusercontent.com/your-repo/ai-devkit-go/main/init-devkit.sh | bash -s /path/to/project
```

## Method 2: Git Template (For Git Projects)

### Setup

1. **Add DevKit to your Git template directory**:
```bash
# Configure git template (one-time)
git config --global init.templateDir ~/.git-template

# Copy DevKit to template
mkdir -p ~/.git-template/.ai-devkit
cp -r /path/to/personal_blog/.ai-devkit/* ~/.git-template/.ai-devkit/
```

2. **New projects automatically get DevKit**:
```bash
git init my-new-project  # DevKit is automatically included!
```

### Manual Install (Existing Projects)

```bash
# From project root
cp -r ~/.git-template/.ai-devkit .
```

## Method 3: Git Submodule (Shared Updates)

### Setup (One-time)

1. **Create DevKit repository** (optional, if you want version control):
```bash
# Initialize DevKit as its own repo
cd /path/to/personal_blog/.ai-devkit
git init
git add .
git commit -m "Initial DevKit"

# Push to remote (optional)
git remote add origin git@github.com:your-org/ai-devkit-go.git
git push -u origin main
```

2. **Add as submodule to projects**:
```bash
cd /path/to/new-project
git submodule add git@github.com:your-org/ai-devkit-go.git .ai-devkit

# Or if DevKit is local
git submodule add /path/to/personal_blog/.ai-devkit .ai-devkit
```

3. **Update DevKit across all projects**:
```bash
# Update DevKit from remote
git submodule update --remote .ai-devkit

# Or update all submodules in a project
git submodule foreach git pull origin main
```

### Clone Project with Submodule

```bash
# Clone project with DevKit
git clone --recurse-submodules git@github.com:your-org/your-project.git

# Or if already cloned
git submodule update --init --recursive
```

## Method 4: Symlink (Single Source)

### Setup

1. **Central DevKit location**:
```bash
mkdir -p ~/dev-tools/ai-devkit-go
cp -r /path/to/personal_blog/.ai-devkit/* ~/dev-tools/ai-devkit-go/
```

2. **Symlink to projects**:
```bash
# For each project
cd /path/to/project
ln -s ~/dev-tools/ai-devkit-go .ai-devkit
```

**Pros**: One source, updates propagate automatically
**Cons**: Less portable, symlinks may not work on all systems

## Comparison

| Method | Pros | Cons | Best For |
|--------|------|------|----------|
| **Install Script** | Simple, portable, isolated | Manual install per project | Most use cases |
| **Git Template** | Auto-included in new projects | Only for git projects | Git-heavy workflows |
| **Git Submodule** | Version control, shared updates | Requires git, setup complexity | Teams, versioned DevKit |
| **Symlink** | Single source, auto-updates | Less portable | Personal projects, same machine |

## Recommended Workflow

**For personal use**: Method 1 (Install Script)
- Simple, flexible
- Each project has its own copy
- Easy to customize per project

**For teams**: Method 3 (Git Submodule)
- Shared DevKit updates
- Version controlled
- Everyone uses same version

**For new projects**: Method 2 (Git Template)
- Automatic inclusion
- No manual steps

## Customization Per Project

After installation, customize:

1. **Domain Context** (required):
   ```bash
   # Edit .ai-devkit/context/core.md
   # Add your project's entities and conventions
   ```

2. **Project Rules** (optional):
   ```bash
   # Edit .ai-devkit/rules/cursor-rules.md
   # Adjust for your specific needs
   ```

3. **Custom Prompts** (optional):
   ```bash
   # Add project-specific prompts to
   # .ai-devkit/prompts/api/
   # or create new categories
   ```

## Updating DevKit

### Method 1 (Copy-based)
```bash
# Update central location
cd ~/dev-tools/ai-devkit-go
git pull  # if using git, or manual update

# Re-install to projects (or merge manually)
./init-devkit.sh /path/to/project  # Will prompt for overwrite
```

### Method 3 (Submodule)
```bash
# Update in each project
cd /path/to/project
git submodule update --remote .ai-devkit
```

## Quick Reference

```bash
# Install to current project
~/.dev-tools/ai-devkit-go/init-devkit.sh .

# Install to specific project
~/.dev-tools/ai-devkit-go/init-devkit.sh /path/to/project

# List projects with DevKit (if using submodules)
find ~/projects -name ".ai-devkit" -type d

# Update all submodules (if using Method 3)
find . -name ".ai-devkit" -type d | xargs -I {} sh -c 'cd {} && git pull'
```

