package cluster

// writeItem writes a config item.
func writeItem(rt *NamespaceRuntime, namespace string, key string, value string, expires int64) error {
	size := int64(len(value))
	// Gate the write before it touches disk: an over-quota config must be
	// rejected outright rather than persisted first and accounted later.
	if err := rt.Quota.Check(key, size); err != nil {
		return err
	}
	op, err := rt.Store.Set(namespace, key, value, expires)
	if err != nil {
		return err
	}
	if err := rt.Store.Commit(op.Seq); err != nil {
		return err
	}
	if err := rt.Quota.Account(key, size); err != nil {
		return err
	}
	return nil
}
