thrift=thrift
idl_path = idl/gift-center

gen_service:
	kitex -module github.com/kouleen/gift-center -service gift.service  $(idl_path)/gift.thrift
