package loader

type Loader interface {
	Load() error
	IsLoaded() error
	Commit() error
}
