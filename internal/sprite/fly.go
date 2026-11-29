package sprite

import (
	"context"
	"fmt"
	"time"

	sprites "github.com/superfly/sprites-go"
)

// FlyBackend drives real Sprites through the official SDK (same version
// Studio uses). Construction refuses to proceed without BOTH an explicit
// Fly token and a D-S authorization reference; every cloud mutation needs
// them, and neither has a default, fallback, or ambient source.
type FlyBackend struct {
	token  string
	dsAuth string
	client *sprites.Client
}

// NewFlyBackend builds the gated backend. Empty token or dsAuth fails
// closed with an error naming the D-S authorization boundary.
func NewFlyBackend(token, dsAuth string) (*FlyBackend, error) {
	if token == "" {
		return nil, fmt.Errorf("sprite: refusing cloud mutation without TRACKER_FLY_TOKEN (D-S authorization required)")
	}
	if dsAuth == "" {
		return nil, fmt.Errorf("sprite: refusing cloud mutation without --ds-auth (D-S authorization required)")
	}
	return &FlyBackend{token: token, dsAuth: dsAuth, client: sprites.New(token)}, nil
}

// DSAuth returns the recorded authorization reference.
func (b *FlyBackend) DSAuth() string { return b.dsAuth }

// Provision creates one labeled sprite and returns its authoritative record.
func (b *FlyBackend) Provision(ctx context.Context, name string) (Ref, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if _, err := b.client.CreateSpriteWithOrg(ctx, name, nil, nil, []string{"tracker-poc"}); err != nil {
		return Ref{}, fmt.Errorf("sprite: create %s: %w", name, err)
	}
	live, err := b.client.GetSprite(ctx, name)
	if err != nil {
		return Ref{}, fmt.Errorf("sprite: read %s: %w", name, err)
	}
	if live.URL == "" {
		_ = b.client.DeleteSprite(ctx, name)
		return Ref{}, fmt.Errorf("sprite: no URL issued for %s", name)
	}
	return Ref{Backend: "fly", Name: name, URL: live.URL}, nil
}

const remoteDir = "/srv/tracker"

// Transfer writes the artifact files to the sprite, verifying presence.
func (b *FlyBackend) Transfer(ctx context.Context, ref Ref, artifact *Artifact) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	sprite := b.client.Sprite(ref.Name)
	for _, f := range artifact.Files {
		raw, err := readArtifactFile(artifact.Dir, f.Path)
		if err != nil {
			return err
		}
		if _, err := sprite.FsWriteControl(ctx, remoteDir+"/"+f.Path, raw); err != nil {
			return fmt.Errorf("sprite: write %s: %w", f.Path, err)
		}
	}
	return nil
}

// Invoke executes the transferred handler with the test payload and
// returns its captured output.
func (b *FlyBackend) Invoke(ctx context.Context, ref Ref, payload []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	sprite := b.client.Sprite(ref.Name)
	if _, err := sprite.FsWriteControl(ctx, remoteDir+"/bundle.json", payload); err != nil {
		return nil, fmt.Errorf("sprite: write bundle: %w", err)
	}
	out, err := sprite.CommandContext(ctx, remoteDir+"/tracker", "sprite-run", "--bundle", remoteDir).Output()
	if err != nil {
		return nil, fmt.Errorf("sprite: invoke: %w", err)
	}
	return out, nil
}

// Retire destroys the sprite.
func (b *FlyBackend) Retire(ctx context.Context, ref Ref) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := b.client.DeleteSprite(ctx, ref.Name); err != nil {
		return fmt.Errorf("sprite: delete %s: %w", ref.Name, err)
	}
	return nil
}
