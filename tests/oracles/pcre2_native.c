/* Independent ovector reference. Build against PCRE2 10.47, never infer spans
 * from capture strings. CLI: pcre2-oracle PATTERN SUBJECT. JSON UTF-8 offsets. */
#define PCRE2_CODE_UNIT_WIDTH 8
#include <pcre2.h>
#include <stdio.h>
#include <string.h>
int main(int argc,char **argv){
 if(argc!=3)return 2;
 char version[64];pcre2_config(PCRE2_CONFIG_VERSION,version);
 if(strncmp(version,"10.47",5)!=0)return 3;
 int error;PCRE2_SIZE offset;
 pcre2_code *code=pcre2_compile((PCRE2_SPTR)argv[1],PCRE2_ZERO_TERMINATED,PCRE2_UTF|PCRE2_UCP|PCRE2_NEVER_BACKSLASH_C|PCRE2_ALT_BSUX,&error,&offset,NULL);
 if(!code){printf("{\"error\":%d,\"offset\":%zu}\n",error,offset);return 0;}
 pcre2_match_context *ctx=pcre2_match_context_create(NULL);
 pcre2_set_match_limit(ctx,1000000);pcre2_set_depth_limit(ctx,1000);pcre2_set_heap_limit(ctx,32768);
 pcre2_match_data *data=pcre2_match_data_create_from_pattern(code,NULL);
 int rc=pcre2_match(code,(PCRE2_SPTR)argv[2],strlen(argv[2]),0,0,data,ctx);
 if(rc==PCRE2_ERROR_NOMATCH)printf("{\"spans\":null}\n");
 else if(rc<0)printf("{\"error\":%d}\n",rc);
 else {uint32_t count;pcre2_pattern_info(code,PCRE2_INFO_CAPTURECOUNT,&count);PCRE2_SIZE *v=pcre2_get_ovector_pointer(data);printf("{\"spans\":[");for(uint32_t i=0;i<=count;i++){if(i)putchar(',');if(v[2*i]==PCRE2_UNSET)printf("[-1,-1]");else printf("[%zu,%zu]",v[2*i],v[2*i+1]);}printf("]}\n");}
 pcre2_match_data_free(data);pcre2_match_context_free(ctx);pcre2_code_free(code);return 0;
}
