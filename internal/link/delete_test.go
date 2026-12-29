package link

import "context"

func (f *fakeRepo) Deactivate(context.Context, int64, string) error { return nil }
