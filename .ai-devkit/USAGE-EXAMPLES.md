# Usage Examples

## Setup for Multiple Projects

### Option A: Quick Copy (Simplest)

```bash
# Copy DevKit to new project
cp -r /path/to/personal_blog/.ai-devkit /path/to/new-project/

# Or use the install script
cd /path/to/personal_blog/.ai-devkit
./init-devkit.sh /path/to/new-project
```

### Option B: Central Repository (Recommended)

```bash
# 1. Move DevKit to central location
mkdir -p ~/dev-tools
mv /path/to/personal_blog/.ai-devkit ~/dev-tools/ai-devkit-go

# 2. Install to any project
~/dev-tools/ai-devkit-go/init-devkit.sh /path/to/new-project
```

### Option C: Git Submodule (For Teams)

```bash
# In each project
git submodule add /path/to/personal_blog/.ai-devkit .ai-devkit

# Or if DevKit is in remote repo
git submodule add git@github.com:your-org/ai-devkit-go.git .ai-devkit
```

## Customization Per Project

After installation, customize these files:

1. **`.ai-devkit/context/core.md`** - Add your domain entities
2. **`.ai-devkit/rules/cursor-rules.md`** - Adjust project-specific rules
3. **`.ai-devkit/rules/guardrails.md`** - Modify if needed

## Example Workflow

### Project 1: Blog System
```bash
# Install
~/dev-tools/ai-devkit-go/init-devkit.sh ~/projects/blog

# Customize domain
vim ~/projects/blog/.ai-devkit/context/core.md
# Add: Post, Comment, User entities
```

### Project 2: E-commerce
```bash
# Install
~/dev-tools/ai-devkit-go/init-devkit.sh ~/projects/ecommerce

# Customize domain
vim ~/projects/ecommerce/.ai-devkit/context/core.md
# Add: Product, Order, Cart entities
```

### Project 3: API Gateway
```bash
# Install
~/dev-tools/ai-devkit-go/init-devkit.sh ~/projects/gateway

# Customize
vim ~/projects/gateway/.ai-devkit/context/core.md
# Add: Route, Endpoint, Middleware entities
```

## Updating DevKit

### If Using Copy Method
```bash
# Update central DevKit
cd ~/dev-tools/ai-devkit-go
# Make changes...

# Re-install to projects (will prompt before overwrite)
./init-devkit.sh ~/projects/blog
./init-devkit.sh ~/projects/ecommerce
```

### If Using Submodule
```bash
# Update DevKit in one project
cd ~/projects/blog
git submodule update --remote .ai-devkit

# Or update all at once
find ~/projects -name ".ai-devkit" -type d | \
  xargs -I {} sh -c 'cd {} && git pull origin main'
```

## Tips

1. **Keep core DevKit unchanged**: Only customize `context/core.md` per project
2. **Version control**: Commit `.ai-devkit/` to each project's repo
3. **Team sync**: Use git submodule if working in teams
4. **Backup**: Keep a copy of your central DevKit location

