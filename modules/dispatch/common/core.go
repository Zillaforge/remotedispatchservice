package common

var _providerMap = make(map[string]interface{})
var _resourceMap = make(map[string]interface{})

func AddResource(name string, value interface{}) {
	_resourceMap[name] = value
}

func GetResource(name string) (resource interface{}) {
	return _resourceMap[name]
}

func AddProvider(name string, value interface{}) {
	_providerMap[name] = value
}

func GetProvider(name string) (provider interface{}) {
	return _providerMap[name]
}
