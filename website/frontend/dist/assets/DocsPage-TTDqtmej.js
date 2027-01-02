import{a as e,c as t,d as n,f as r,i,l as a,n as o,o as s,p as c,r as l,s as u,t as d,u as f}from"./index-Br2qsoLg.js";var p={name:`chevron-down`,size:24,node:[[`path`,{d:`m6 9 6 6 6-6`,key:`qrunsl`}]]};p.node;var m=s(p),h=c(f(),1),g=l();function _({code:e,language:t=`ts`,title:n}){return g.jsxs(`div`,{className:`rounded-lg border border-white/10 bg-[#1B1B1B] overflow-hidden`,children:[n&&g.jsxs(`div`,{className:`flex items-center justify-between px-[1rem] py-[0.618rem] border-b border-white/10 bg-[#222222]`,children:[g.jsx(`span`,{className:`phi-text-sm font-mono text-[#F4F0E9]/60`,children:n}),g.jsxs(`div`,{className:`flex items-center gap-[0.618rem]`,children:[g.jsx(`span`,{className:`phi-text-micro uppercase tracking-wider text-[#F4F0E9]/40 font-mono`,children:t}),g.jsx(d,{text:e})]})]}),g.jsx(`pre`,{className:`p-[1rem] overflow-x-auto phi-text-sm leading-[1.618] font-mono text-[#F4F0E9]/90`,children:g.jsx(`code`,{children:e})})]})}function v(e,t){let n=t||{};return(e[e.length-1]===``?[...e,``]:e).join((n.padRight?` `:``)+`,`+(n.padLeft===!1?``:` `)).trim()}var y=/^[$_\p{ID_Start}][$_\u{200C}\u{200D}\p{ID_Continue}]*$/u,b=/^[$_\p{ID_Start}][-$_\u{200C}\u{200D}\p{ID_Continue}]*$/u,x={};function S(e,t){return((t||x).jsx?b:y).test(e)}var ee=/[ \t\n\f\r]/g;function C(e){return e.replace(ee,``)===``}var w=class{constructor(e,t,n){this.normal=t,this.property=e,n&&(this.space=n)}};w.prototype.normal={},w.prototype.property={},w.prototype.space=void 0;function T(e,t){let n={},r={};for(let t of e)Object.assign(n,t.property),Object.assign(r,t.normal);return new w(n,r,t)}function E(e){return e.toLowerCase()}var D=class{constructor(e,t){this.attribute=t,this.property=e}};D.prototype.attribute=``,D.prototype.booleanish=!1,D.prototype.boolean=!1,D.prototype.commaOrSpaceSeparated=!1,D.prototype.commaSeparated=!1,D.prototype.defined=!1,D.prototype.mustUseProperty=!1,D.prototype.number=!1,D.prototype.overloadedBoolean=!1,D.prototype.property=``,D.prototype.spaceSeparated=!1,D.prototype.space=void 0;var te=r({boolean:()=>O,booleanish:()=>k,commaOrSpaceSeparated:()=>N,commaSeparated:()=>M,number:()=>A,overloadedBoolean:()=>re,spaceSeparated:()=>j}),ne=0,O=ie(),k=ie(),re=ie(),A=ie(),j=ie(),M=ie(),N=ie();function ie(){return 2**++ne}var ae=Object.keys(te),oe=class extends D{constructor(e,t,n,r){let i=-1;if(super(e,t),se(this,`space`,r),typeof n==`number`)for(;++i<ae.length;){let e=ae[i];se(this,ae[i],(n&te[e])===te[e])}}};oe.prototype.defined=!0;function se(e,t,n){n&&(e[t]=n)}function ce(e){let t={},n={};for(let[r,i]of Object.entries(e.properties)){let a=new oe(r,e.transform(e.attributes||{},r),i,e.space);e.mustUseProperty&&e.mustUseProperty.includes(r)&&(a.mustUseProperty=!0),t[r]=a,n[E(r)]=r,n[E(a.attribute)]=r}return new w(t,n,e.space)}var le=ce({properties:{ariaActiveDescendant:null,ariaAtomic:k,ariaAutoComplete:null,ariaBusy:k,ariaChecked:k,ariaColCount:A,ariaColIndex:A,ariaColSpan:A,ariaControls:j,ariaCurrent:null,ariaDescribedBy:j,ariaDetails:null,ariaDisabled:k,ariaDropEffect:j,ariaErrorMessage:null,ariaExpanded:k,ariaFlowTo:j,ariaGrabbed:k,ariaHasPopup:null,ariaHidden:k,ariaInvalid:null,ariaKeyShortcuts:null,ariaLabel:null,ariaLabelledBy:j,ariaLevel:A,ariaLive:null,ariaModal:k,ariaMultiLine:k,ariaMultiSelectable:k,ariaOrientation:null,ariaOwns:j,ariaPlaceholder:null,ariaPosInSet:A,ariaPressed:k,ariaReadOnly:k,ariaRelevant:null,ariaRequired:k,ariaRoleDescription:j,ariaRowCount:A,ariaRowIndex:A,ariaRowSpan:A,ariaSelected:k,ariaSetSize:A,ariaSort:null,ariaValueMax:A,ariaValueMin:A,ariaValueNow:A,ariaValueText:null,role:null},transform(e,t){return t===`role`?t:`aria-`+t.slice(4).toLowerCase()}});function ue(e,t){return t in e?e[t]:t}function de(e,t){return ue(e,t.toLowerCase())}var fe=ce({attributes:{acceptcharset:`accept-charset`,classname:`class`,htmlfor:`for`,httpequiv:`http-equiv`},mustUseProperty:[`checked`,`multiple`,`muted`,`selected`],properties:{abbr:null,accept:M,acceptCharset:j,accessKey:j,action:null,allow:null,allowFullScreen:O,allowPaymentRequest:O,allowUserMedia:O,alpha:O,alt:null,as:null,async:O,autoCapitalize:null,autoComplete:j,autoFocus:O,autoPlay:O,blocking:j,capture:null,charSet:null,checked:O,cite:null,className:j,closedBy:null,colorSpace:null,cols:A,colSpan:A,command:null,commandFor:null,content:null,contentEditable:k,controls:O,controlsList:j,coords:A|M,crossOrigin:null,data:null,dateTime:null,decoding:null,default:O,defer:O,dir:null,dirName:null,disabled:O,download:re,draggable:k,encType:null,enterKeyHint:null,fetchPriority:null,form:null,formAction:null,formEncType:null,formMethod:null,formNoValidate:O,formTarget:null,headers:j,height:A,hidden:re,high:A,href:null,hrefLang:null,htmlFor:j,httpEquiv:j,id:null,imageSizes:null,imageSrcSet:null,inert:O,inputMode:null,integrity:null,is:null,isMap:O,itemId:null,itemProp:j,itemRef:j,itemScope:O,itemType:j,kind:null,label:null,lang:null,language:null,list:null,loading:null,loop:O,low:A,manifest:null,max:null,maxLength:A,media:null,method:null,min:null,minLength:A,multiple:O,muted:O,name:null,nonce:null,noModule:O,noValidate:O,onAbort:null,onAfterPrint:null,onAuxClick:null,onBeforeMatch:null,onBeforePrint:null,onBeforeToggle:null,onBeforeUnload:null,onBlur:null,onCancel:null,onCanPlay:null,onCanPlayThrough:null,onChange:null,onClick:null,onClose:null,onContextLost:null,onContextMenu:null,onContextRestored:null,onCopy:null,onCueChange:null,onCut:null,onDblClick:null,onDrag:null,onDragEnd:null,onDragEnter:null,onDragExit:null,onDragLeave:null,onDragOver:null,onDragStart:null,onDrop:null,onDurationChange:null,onEmptied:null,onEnded:null,onError:null,onFocus:null,onFormData:null,onHashChange:null,onInput:null,onInvalid:null,onKeyDown:null,onKeyPress:null,onKeyUp:null,onLanguageChange:null,onLoad:null,onLoadedData:null,onLoadedMetadata:null,onLoadEnd:null,onLoadStart:null,onMessage:null,onMessageError:null,onMouseDown:null,onMouseEnter:null,onMouseLeave:null,onMouseMove:null,onMouseOut:null,onMouseOver:null,onMouseUp:null,onOffline:null,onOnline:null,onPageHide:null,onPageShow:null,onPaste:null,onPause:null,onPlay:null,onPlaying:null,onPopState:null,onProgress:null,onRateChange:null,onRejectionHandled:null,onReset:null,onResize:null,onScroll:null,onScrollEnd:null,onSecurityPolicyViolation:null,onSeeked:null,onSeeking:null,onSelect:null,onSlotChange:null,onStalled:null,onStorage:null,onSubmit:null,onSuspend:null,onTimeUpdate:null,onToggle:null,onUnhandledRejection:null,onUnload:null,onVolumeChange:null,onWaiting:null,onWheel:null,open:O,optimum:A,pattern:null,ping:j,placeholder:null,playsInline:O,popover:null,popoverTarget:null,popoverTargetAction:null,poster:null,preload:null,readOnly:O,referrerPolicy:null,rel:j,required:O,reversed:O,rows:A,rowSpan:A,sandbox:j,scope:null,scoped:O,seamless:O,selected:O,shadowRootClonable:O,shadowRootCustomElementRegistry:O,shadowRootDelegatesFocus:O,shadowRootMode:null,shadowRootSerializable:O,shape:null,size:A,sizes:null,slot:null,span:A,spellCheck:k,src:null,srcDoc:null,srcLang:null,srcSet:null,start:A,step:null,style:null,tabIndex:A,target:null,title:null,translate:null,type:null,typeMustMatch:O,useMap:null,value:k,width:A,wrap:null,writingSuggestions:null,align:null,aLink:null,archive:j,axis:null,background:null,bgColor:null,border:A,borderColor:null,bottomMargin:A,cellPadding:null,cellSpacing:null,char:null,charOff:null,classId:null,clear:null,code:null,codeBase:null,codeType:null,color:null,compact:O,declare:O,event:null,face:null,frame:null,frameBorder:null,hSpace:A,leftMargin:A,link:null,longDesc:null,lowSrc:null,marginHeight:A,marginWidth:A,noResize:O,noHref:O,noShade:O,noWrap:O,object:null,profile:null,prompt:null,rev:null,rightMargin:A,rules:null,scheme:null,scrolling:k,standby:null,summary:null,text:null,topMargin:A,valueType:null,version:null,vAlign:null,vLink:null,vSpace:A,allowTransparency:null,autoCorrect:null,autoSave:null,credentialless:O,disablePictureInPicture:O,disableRemotePlayback:O,exportParts:M,part:j,prefix:null,property:null,results:A,security:null,unselectable:null},space:`html`,transform:de}),pe=ce({attributes:{accentHeight:`accent-height`,alignmentBaseline:`alignment-baseline`,arabicForm:`arabic-form`,baselineShift:`baseline-shift`,capHeight:`cap-height`,className:`class`,clipPath:`clip-path`,clipRule:`clip-rule`,colorInterpolation:`color-interpolation`,colorInterpolationFilters:`color-interpolation-filters`,colorProfile:`color-profile`,colorRendering:`color-rendering`,crossOrigin:`crossorigin`,dataType:`datatype`,dominantBaseline:`dominant-baseline`,enableBackground:`enable-background`,fillOpacity:`fill-opacity`,fillRule:`fill-rule`,floodColor:`flood-color`,floodOpacity:`flood-opacity`,fontFamily:`font-family`,fontSize:`font-size`,fontSizeAdjust:`font-size-adjust`,fontStretch:`font-stretch`,fontStyle:`font-style`,fontVariant:`font-variant`,fontWeight:`font-weight`,glyphName:`glyph-name`,glyphOrientationHorizontal:`glyph-orientation-horizontal`,glyphOrientationVertical:`glyph-orientation-vertical`,hrefLang:`hreflang`,horizAdvX:`horiz-adv-x`,horizOriginX:`horiz-origin-x`,horizOriginY:`horiz-origin-y`,imageRendering:`image-rendering`,letterSpacing:`letter-spacing`,lightingColor:`lighting-color`,markerEnd:`marker-end`,markerMid:`marker-mid`,markerStart:`marker-start`,maskType:`mask-type`,navDown:`nav-down`,navDownLeft:`nav-down-left`,navDownRight:`nav-down-right`,navLeft:`nav-left`,navNext:`nav-next`,navPrev:`nav-prev`,navRight:`nav-right`,navUp:`nav-up`,navUpLeft:`nav-up-left`,navUpRight:`nav-up-right`,onAbort:`onabort`,onActivate:`onactivate`,onAfterPrint:`onafterprint`,onBeforePrint:`onbeforeprint`,onBegin:`onbegin`,onCancel:`oncancel`,onCanPlay:`oncanplay`,onCanPlayThrough:`oncanplaythrough`,onChange:`onchange`,onClick:`onclick`,onClose:`onclose`,onCopy:`oncopy`,onCueChange:`oncuechange`,onCut:`oncut`,onDblClick:`ondblclick`,onDrag:`ondrag`,onDragEnd:`ondragend`,onDragEnter:`ondragenter`,onDragExit:`ondragexit`,onDragLeave:`ondragleave`,onDragOver:`ondragover`,onDragStart:`ondragstart`,onDrop:`ondrop`,onDurationChange:`ondurationchange`,onEmptied:`onemptied`,onEnd:`onend`,onEnded:`onended`,onError:`onerror`,onFocus:`onfocus`,onFocusIn:`onfocusin`,onFocusOut:`onfocusout`,onHashChange:`onhashchange`,onInput:`oninput`,onInvalid:`oninvalid`,onKeyDown:`onkeydown`,onKeyPress:`onkeypress`,onKeyUp:`onkeyup`,onLoad:`onload`,onLoadedData:`onloadeddata`,onLoadedMetadata:`onloadedmetadata`,onLoadStart:`onloadstart`,onMessage:`onmessage`,onMouseDown:`onmousedown`,onMouseEnter:`onmouseenter`,onMouseLeave:`onmouseleave`,onMouseMove:`onmousemove`,onMouseOut:`onmouseout`,onMouseOver:`onmouseover`,onMouseUp:`onmouseup`,onMouseWheel:`onmousewheel`,onOffline:`onoffline`,onOnline:`ononline`,onPageHide:`onpagehide`,onPageShow:`onpageshow`,onPaste:`onpaste`,onPause:`onpause`,onPlay:`onplay`,onPlaying:`onplaying`,onPopState:`onpopstate`,onProgress:`onprogress`,onRateChange:`onratechange`,onRepeat:`onrepeat`,onReset:`onreset`,onResize:`onresize`,onScroll:`onscroll`,onSeeked:`onseeked`,onSeeking:`onseeking`,onSelect:`onselect`,onShow:`onshow`,onStalled:`onstalled`,onStorage:`onstorage`,onSubmit:`onsubmit`,onSuspend:`onsuspend`,onTimeUpdate:`ontimeupdate`,onToggle:`ontoggle`,onUnload:`onunload`,onVolumeChange:`onvolumechange`,onWaiting:`onwaiting`,onZoom:`onzoom`,overlinePosition:`overline-position`,overlineThickness:`overline-thickness`,paintOrder:`paint-order`,panose1:`panose-1`,pointerEvents:`pointer-events`,referrerPolicy:`referrerpolicy`,renderingIntent:`rendering-intent`,shapeRendering:`shape-rendering`,stopColor:`stop-color`,stopOpacity:`stop-opacity`,strikethroughPosition:`strikethrough-position`,strikethroughThickness:`strikethrough-thickness`,strokeDashArray:`stroke-dasharray`,strokeDashOffset:`stroke-dashoffset`,strokeLineCap:`stroke-linecap`,strokeLineJoin:`stroke-linejoin`,strokeMiterLimit:`stroke-miterlimit`,strokeOpacity:`stroke-opacity`,strokeWidth:`stroke-width`,tabIndex:`tabindex`,textAnchor:`text-anchor`,textDecoration:`text-decoration`,textRendering:`text-rendering`,transformOrigin:`transform-origin`,typeOf:`typeof`,underlinePosition:`underline-position`,underlineThickness:`underline-thickness`,unicodeBidi:`unicode-bidi`,unicodeRange:`unicode-range`,unitsPerEm:`units-per-em`,vAlphabetic:`v-alphabetic`,vHanging:`v-hanging`,vIdeographic:`v-ideographic`,vMathematical:`v-mathematical`,vectorEffect:`vector-effect`,vertAdvY:`vert-adv-y`,vertOriginX:`vert-origin-x`,vertOriginY:`vert-origin-y`,wordSpacing:`word-spacing`,writingMode:`writing-mode`,xHeight:`x-height`,playbackOrder:`playbackorder`,timelineBegin:`timelinebegin`},properties:{about:N,accentHeight:A,accumulate:null,additive:null,alignmentBaseline:null,alphabetic:A,amplitude:A,arabicForm:null,ascent:A,attributeName:null,attributeType:null,azimuth:A,bandwidth:null,baselineShift:null,baseFrequency:null,baseProfile:null,bbox:null,begin:null,bias:A,by:null,calcMode:null,capHeight:A,className:j,clip:null,clipPath:null,clipPathUnits:null,clipRule:null,color:null,colorInterpolation:null,colorInterpolationFilters:null,colorProfile:null,colorRendering:null,content:null,contentScriptType:null,contentStyleType:null,crossOrigin:null,cursor:null,cx:null,cy:null,d:null,dataType:null,defaultAction:null,descent:A,diffuseConstant:A,direction:null,display:null,dur:null,divisor:A,dominantBaseline:null,download:O,dx:null,dy:null,edgeMode:null,editable:null,elevation:A,enableBackground:null,end:null,event:null,exponent:A,externalResourcesRequired:null,fill:null,fillOpacity:A,fillRule:null,filter:null,filterRes:null,filterUnits:null,floodColor:null,floodOpacity:null,focusable:null,focusHighlight:null,fontFamily:null,fontSize:null,fontSizeAdjust:null,fontStretch:null,fontStyle:null,fontVariant:null,fontWeight:null,format:null,fr:null,from:null,fx:null,fy:null,g1:M,g2:M,glyphName:M,glyphOrientationHorizontal:null,glyphOrientationVertical:null,glyphRef:null,gradientTransform:null,gradientUnits:null,handler:null,hanging:A,hatchContentUnits:null,hatchUnits:null,height:null,href:null,hrefLang:null,horizAdvX:A,horizOriginX:A,horizOriginY:A,id:null,ideographic:A,imageRendering:null,initialVisibility:null,in:null,in2:null,intercept:A,k:A,k1:A,k2:A,k3:A,k4:A,kernelMatrix:N,kernelUnitLength:null,keyPoints:null,keySplines:null,keyTimes:null,kerning:null,lang:null,lengthAdjust:null,letterSpacing:null,lightingColor:null,limitingConeAngle:A,local:null,markerEnd:null,markerMid:null,markerStart:null,markerHeight:null,markerUnits:null,markerWidth:null,mask:null,maskContentUnits:null,maskType:null,maskUnits:null,mathematical:null,max:null,media:null,mediaCharacterEncoding:null,mediaContentEncodings:null,mediaSize:A,mediaTime:null,method:null,min:null,mode:null,name:null,navDown:null,navDownLeft:null,navDownRight:null,navLeft:null,navNext:null,navPrev:null,navRight:null,navUp:null,navUpLeft:null,navUpRight:null,numOctaves:null,observer:null,offset:null,onAbort:null,onActivate:null,onAfterPrint:null,onBeforePrint:null,onBegin:null,onCancel:null,onCanPlay:null,onCanPlayThrough:null,onChange:null,onClick:null,onClose:null,onCopy:null,onCueChange:null,onCut:null,onDblClick:null,onDrag:null,onDragEnd:null,onDragEnter:null,onDragExit:null,onDragLeave:null,onDragOver:null,onDragStart:null,onDrop:null,onDurationChange:null,onEmptied:null,onEnd:null,onEnded:null,onError:null,onFocus:null,onFocusIn:null,onFocusOut:null,onHashChange:null,onInput:null,onInvalid:null,onKeyDown:null,onKeyPress:null,onKeyUp:null,onLoad:null,onLoadedData:null,onLoadedMetadata:null,onLoadStart:null,onMessage:null,onMouseDown:null,onMouseEnter:null,onMouseLeave:null,onMouseMove:null,onMouseOut:null,onMouseOver:null,onMouseUp:null,onMouseWheel:null,onOffline:null,onOnline:null,onPageHide:null,onPageShow:null,onPaste:null,onPause:null,onPlay:null,onPlaying:null,onPopState:null,onProgress:null,onRateChange:null,onRepeat:null,onReset:null,onResize:null,onScroll:null,onSeeked:null,onSeeking:null,onSelect:null,onShow:null,onStalled:null,onStorage:null,onSubmit:null,onSuspend:null,onTimeUpdate:null,onToggle:null,onUnload:null,onVolumeChange:null,onWaiting:null,onZoom:null,opacity:null,operator:null,order:null,orient:null,orientation:null,origin:null,overflow:null,overlay:null,overlinePosition:A,overlineThickness:A,paintOrder:null,panose1:null,path:null,pathLength:A,patternContentUnits:null,patternTransform:null,patternUnits:null,phase:null,ping:j,pitch:null,playbackOrder:null,pointerEvents:null,points:null,pointsAtX:A,pointsAtY:A,pointsAtZ:A,preserveAlpha:null,preserveAspectRatio:null,primitiveUnits:null,propagate:null,property:N,r:null,radius:null,referrerPolicy:null,refX:null,refY:null,rel:N,rev:N,renderingIntent:null,repeatCount:null,repeatDur:null,requiredExtensions:N,requiredFeatures:N,requiredFonts:N,requiredFormats:N,resource:null,restart:null,result:null,rotate:null,rx:null,ry:null,scale:null,seed:null,shapeRendering:null,side:null,slope:null,snapshotTime:null,specularConstant:A,specularExponent:A,spreadMethod:null,spacing:null,startOffset:null,stdDeviation:null,stemh:null,stemv:null,stitchTiles:null,stopColor:null,stopOpacity:null,strikethroughPosition:A,strikethroughThickness:A,string:null,stroke:null,strokeDashArray:N,strokeDashOffset:null,strokeLineCap:null,strokeLineJoin:null,strokeMiterLimit:A,strokeOpacity:A,strokeWidth:null,style:null,surfaceScale:A,syncBehavior:null,syncBehaviorDefault:null,syncMaster:null,syncTolerance:null,syncToleranceDefault:null,systemLanguage:N,tabIndex:A,tableValues:null,target:null,targetX:A,targetY:A,textAnchor:null,textDecoration:null,textRendering:null,textLength:null,timelineBegin:null,title:null,transformBehavior:null,type:null,typeOf:N,to:null,transform:null,transformOrigin:null,u1:null,u2:null,underlinePosition:A,underlineThickness:A,unicode:null,unicodeBidi:null,unicodeRange:null,unitsPerEm:A,values:null,vAlphabetic:A,vMathematical:A,vectorEffect:null,vHanging:A,vIdeographic:A,version:null,vertAdvY:A,vertOriginX:A,vertOriginY:A,viewBox:null,viewTarget:null,visibility:null,width:null,widths:null,wordSpacing:null,writingMode:null,x:null,x1:null,x2:null,xChannelSelector:null,xHeight:A,y:null,y1:null,y2:null,yChannelSelector:null,z:null,zoomAndPan:null},space:`svg`,transform:ue}),me=ce({properties:{xLinkActuate:null,xLinkArcRole:null,xLinkHref:null,xLinkRole:null,xLinkShow:null,xLinkTitle:null,xLinkType:null},space:`xlink`,transform(e,t){return`xlink:`+t.slice(5).toLowerCase()}}),he=ce({attributes:{xmlnsxlink:`xmlns:xlink`},properties:{xmlnsXLink:null,xmlns:null},space:`xmlns`,transform:de}),ge=ce({properties:{xmlBase:null,xmlLang:null,xmlSpace:null},space:`xml`,transform(e,t){return`xml:`+t.slice(3).toLowerCase()}}),_e={classId:`classID`,dataType:`datatype`,itemId:`itemID`,strokeDashArray:`strokeDasharray`,strokeDashOffset:`strokeDashoffset`,strokeLineCap:`strokeLinecap`,strokeLineJoin:`strokeLinejoin`,strokeMiterLimit:`strokeMiterlimit`,typeOf:`typeof`,xLinkActuate:`xlinkActuate`,xLinkArcRole:`xlinkArcrole`,xLinkHref:`xlinkHref`,xLinkRole:`xlinkRole`,xLinkShow:`xlinkShow`,xLinkTitle:`xlinkTitle`,xLinkType:`xlinkType`,xmlnsXLink:`xmlnsXlink`},et=/[A-Z]/g,tt=/-[a-z]/g,nt=/^data[-\w.:]+$/i;function rt(e,t){let n=E(t),r=t,i=D;if(n in e.normal)return e.property[e.normal[n]];if(n.length>4&&n.slice(0,4)===`data`&&nt.test(t)){if(t.charAt(4)===`-`){let e=t.slice(5).replace(tt,at);r=`data`+e.charAt(0).toUpperCase()+e.slice(1)}else{let e=t.slice(4);if(!tt.test(e)){let n=e.replace(et,it);n.charAt(0)!==`-`&&(n=`-`+n),t=`data`+n}}i=oe}return new i(r,t)}function it(e){return`-`+e.toLowerCase()}function at(e){return e.charAt(1).toUpperCase()}var ot=T([le,fe,me,he,ge],`html`),st=T([le,pe,me,he,ge],`svg`),ct=/\/\*(?:[^*]|\*(?!\/))*\*\//g,lt=/\n/g,ut=/^\s*/,dt=/^(\*?[-#/*\\\w]+(\[[0-9a-z_-]+\])?)\s*/,ft=/^:\s*/,pt=/^((?:'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|url\((?:'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|[^)]*)\)|[^};])+)/,mt=/^[;\s]*/,ht=`
`,gt=`/`,_t=`*`,en=``,tn=`comment`,nn=`declaration`;function rn(e,t){if(typeof e!=`string`)throw TypeError(`First argument must be a string`);if(!e)return[];t||={};var n=1,r=1;function i(e){var t=e.match(lt);t&&(n+=t.length);var i=e.lastIndexOf(ht);r=~i?e.length-i:r+e.length}function a(){var e={line:n,column:r};return function(t){return t.position=new o(e),l(),t}}function o(e){this.start=e,this.end={line:n,column:r},this.source=t.source}o.prototype.content=e;function s(i){var a=Error(t.source+`:`+n+`:`+r+`: `+i);if(a.reason=i,a.filename=t.source,a.line=n,a.column=r,a.source=e,!t.silent)throw a}function c(t){var n=t.exec(e);if(n){var r=n[0];return i(r),e=e.slice(r.length),n}}function l(){c(ut)}function u(e){for(var t;t=d();)e.push(t);return e}function d(){var t=a();if(gt==e.charAt(0)&&_t==e.charAt(1)){for(var n=2;en!=e.charAt(n)&&(_t!=e.charAt(n)||gt!=e.charAt(n+1));)++n;if(n+=2,en===e.charAt(n-1))return s(`End of comment missing`);var o=e.slice(2,n-2);return r+=2,i(o),e=e.slice(n),r+=2,t({type:tn,comment:o})}}function f(){var e=a(),t=c(dt);if(t){if(d(),!c(ft))return s(`property missing ':'`);var n=c(pt),r=e({type:nn,property:t[0].replace(ct,en).trim(),value:n?n[0].replace(ct,en).trim():en});return c(mt),r}}return l(),function(){var e=[];u(e);for(var t;t=f();)e.push(t),u(e);return e}()}function an(e,t){let n=null;if(!e||typeof e!=`string`)return n;let r=rn(e),i=typeof t==`function`;return r.forEach(e=>{if(e.type!==`declaration`)return;let{property:r,value:a}=e;i?t(r,a,e):a&&(n??={},n[r]=a)}),n}var on=cn(`end`),sn=cn(`start`);function cn(e){return function(t){let n=t&&t.position&&t.position[e]||{};if(typeof n.line==`number`&&n.line>0&&typeof n.column==`number`&&n.column>0)return{line:n.line,column:n.column,offset:typeof n.offset==`number`&&n.offset>-1?n.offset:void 0}}}function ln(e){return!e||typeof e!=`object`?``:`position`in e||`type`in e?dn(e.position):`start`in e||`end`in e?dn(e):`line`in e||`column`in e?un(e):``}function un(e){return fn(e&&e.line)+`:`+fn(e&&e.column)}function dn(e){return un(e&&e.start)+`-`+un(e&&e.end)}function fn(e){return e&&typeof e==`number`?e:1}var pn=class extends Error{constructor(e,t,n){super(),typeof t==`string`&&(n=t,t=void 0);let r=``,i={},a=!1;if(t&&(i=`line`in t&&`column`in t||`start`in t&&`end`in t?{place:t}:`type`in t?{ancestors:[t],place:t.position}:{...t}),typeof e==`string`?r=e:!i.cause&&e&&(a=!0,r=e.message,i.cause=e),!i.ruleId&&!i.source&&typeof n==`string`){let e=n.indexOf(`:`);e===-1?i.ruleId=n:(i.source=n.slice(0,e),i.ruleId=n.slice(e+1))}if(!i.place&&i.ancestors){let e=i.ancestors[i.ancestors.length-1];e&&(i.place=e.position)}let o=i.place&&`start`in i.place?i.place.start:i.place;this.ancestors=i.ancestors||void 0,this.cause=i.cause||void 0,this.column=o?o.column:void 0,this.fatal=void 0,this.file=``,this.message=r,this.line=o?o.line:void 0,this.name=ln(i.place)||`1:1`,this.place=i.place||void 0,this.reason=this.message,this.ruleId=i.ruleId||void 0,this.source=i.source||void 0,this.stack=a&&i.cause&&typeof i.cause.stack==`string`?i.cause.stack:``,this.actual=void 0,this.expected=void 0,this.note=void 0,this.url=void 0}};Object.defineProperties(pn.prototype,{file:{configurable:!0,enumerable:!0,value:``,writable:!0},name:{configurable:!0,enumerable:!0,value:``,writable:!0},reason:{configurable:!0,enumerable:!0,value:``,writable:!0},message:{configurable:!0,enumerable:!0,value:``,writable:!0},stack:{configurable:!0,enumerable:!0,value:``,writable:!0},column:{configurable:!0,enumerable:!0,writable:!0},line:{configurable:!0,enumerable:!0,writable:!0},ancestors:{configurable:!0,enumerable:!0,writable:!0},cause:{configurable:!0,enumerable:!0,writable:!0},fatal:{configurable:!0,enumerable:!0,writable:!0},place:{configurable:!0,enumerable:!0,writable:!0},ruleId:{configurable:!0,enumerable:!0,writable:!0},source:{configurable:!0,enumerable:!0,writable:!0}});var mn={}.hasOwnProperty,hn=new Map,gn=/[A-Z]/g,_n=/-([a-z])/g,er=new Set([`table`,`tbody`,`thead`,`tfoot`,`tr`]),tr=new Set([`td`,`th`]),nr=`https://github.com/syntax-tree/hast-util-to-jsx-runtime`;function rr(e,t){if(!t||t.Fragment===void 0)throw TypeError("Expected `Fragment` in options");let n=t.filePath||void 0,r;if(t.development){if(typeof t.jsxDEV!=`function`)throw TypeError("Expected `jsxDEV` in options when `development: true`");r=function(e,t){return function(n,r,i,a){let o=Array.isArray(i.children),s=sn(n);return t(r,i,a,o,{columnNumber:s?s.column-1:void 0,fileName:e,lineNumber:s?s.line:void 0},void 0)}}(n,t.jsxDEV)}else{if(typeof t.jsx!=`function`)throw TypeError("Expected `jsx` in production options");if(typeof t.jsxs!=`function`)throw TypeError("Expected `jsxs` in production options");r=function(e,t,n){return function(e,r,i,a){let o=Array.isArray(i.children)?n:t;return a?o(r,i,a):o(r,i)}}(n,t.jsx,t.jsxs)}let i={Fragment:t.Fragment,ancestors:[],components:t.components||{},create:r,elementAttributeNameCase:t.elementAttributeNameCase||`react`,evaluater:t.createEvaluater?t.createEvaluater():void 0,filePath:n,ignoreInvalidStyle:t.ignoreInvalidStyle||!1,passKeys:t.passKeys!==!1,passNode:t.passNode||!1,schema:t.space===`svg`?st:ot,stylePropertyNameCase:t.stylePropertyNameCase||`dom`,tableCellAlignToStyle:t.tableCellAlignToStyle!==!1},a=ir(i,e,void 0);return a&&typeof a!=`string`?a:i.create(e,i.Fragment,{children:a||void 0},void 0)}function ir(e,t,n){if(t.type===`element`)return ar(e,t,n);if(t.type===`mdxFlowExpression`||t.type===`mdxTextExpression`)return or(e,t);if(t.type===`mdxJsxFlowElement`||t.type===`mdxJsxTextElement`)return sr(e,t,n);if(t.type===`mdxjsEsm`)return function(e,t){if(t.data&&t.data.estree&&e.evaluater)return e.evaluater.evaluateProgram(t.data.estree);gr(e,t.position)}(e,t);if(t.type===`root`)return function(e,t,n){let r={};return lr(r,fr(e,t)),e.create(t,e.Fragment,r,n)}(e,t,n);if(t.type===`text`)return t.value}function ar(e,t,n){let r=e.schema,i=r;t.tagName.toLowerCase()===`svg`&&r.space===`html`&&(i=st,e.schema=i),e.ancestors.push(t);let a=hr(e,t.tagName,!1),o=ur(e,t),s=fr(e,t);return er.has(t.tagName)&&(s=s.filter(function(e){return typeof e!=`string`||!(typeof e==`object`?e.type===`text`&&C(e.value):C(e))})),cr(e,o,a,t),lr(o,s),e.ancestors.pop(),e.schema=r,e.create(t,a,o,n)}function or(e,t){if(t.data&&t.data.estree&&e.evaluater){let n=t.data.estree.body[0];return n.type,e.evaluater.evaluateExpression(n.expression)}gr(e,t.position)}function sr(e,t,n){let r=e.schema,i=r;t.name===`svg`&&r.space===`html`&&(i=st,e.schema=i),e.ancestors.push(t);let a=t.name===null?e.Fragment:hr(e,t.name,!0),o=dr(e,t),s=fr(e,t);return cr(e,o,a,t),lr(o,s),e.ancestors.pop(),e.schema=r,e.create(t,a,o,n)}function cr(e,t,n,r){typeof n!=`string`&&n!==e.Fragment&&e.passNode&&(t.node=r)}function lr(e,t){if(t.length>0){let n=t.length>1?t:t[0];n&&(e.children=n)}}function ur(e,t){let n={},r,i;for(i in t.properties)if(i!==`children`&&mn.call(t.properties,i)){let a=pr(e,i,t.properties[i]);if(a){let[i,o]=a;e.tableCellAlignToStyle&&i===`align`&&typeof o==`string`&&tr.has(t.tagName)?r=o:n[i]=o}}if(r){let t=n.style||={};t[e.stylePropertyNameCase===`css`?`text-align`:`textAlign`]=r}return n}function dr(e,t){let n={};for(let r of t.attributes)if(r.type===`mdxJsxExpressionAttribute`){if(r.data&&r.data.estree&&e.evaluater){let t=r.data.estree.body[0];t.type;let i=t.expression;i.type;let a=i.properties[0];a.type,Object.assign(n,e.evaluater.evaluateExpression(a.argument))}else gr(e,t.position)}else{let{name:i}=r,a;if(r.value&&typeof r.value==`object`){if(r.value.data&&r.value.data.estree&&e.evaluater){let t=r.value.data.estree.body[0];t.type,a=e.evaluater.evaluateExpression(t.expression)}else gr(e,t.position)}else a=r.value===null||r.value;n[i]=a}return n}function fr(e,t){let n=[],r=-1,i=e.passKeys?new Map:hn;for(;++r<t.children.length;){let a=t.children[r],o;if(e.passKeys){let e=a.type===`element`?a.tagName:a.type===`mdxJsxFlowElement`||a.type===`mdxJsxTextElement`?a.name:void 0;if(e){let t=i.get(e)||0;o=e+`-`+t,i.set(e,t+1)}}let s=ir(e,a,o);s!==void 0&&n.push(s)}return n}function pr(e,t,n){if(n==null||typeof n==`number`&&Number.isNaN(n))return;let r=rt(e.schema,t);return Array.isArray(n)&&(n=r.commaSeparated?v(n):n.join(` `).trim()),r.property===`style`?[`style`,typeof n==`object`?e.stylePropertyNameCase===`dom`?n:_r(n):mr(e,String(n))]:[e.elementAttributeNameCase===`react`&&r.space?_e[r.property]||r.property:r.attribute,n]}function mr(e,t){let n={};try{an(t,function(t,r){if(t&&r){let i=t;i.slice(0,2)!==`--`&&(i=i.toLowerCase(),e.stylePropertyNameCase===`dom`&&(i.slice(0,4)===`-ms-`&&(i=i.slice(1)),i=i.replace(_n,ni))),n[i]=r}})}catch(t){if(e.ignoreInvalidStyle)return{};let n=t,r=new pn("Cannot parse `style` attribute",{ancestors:e.ancestors,cause:n,ruleId:`style`,source:`hast-util-to-jsx-runtime`});throw r.file=e.filePath||void 0,r.url=nr+`#cannot-parse-style-attribute`,r}return n}function hr(e,t,n){let r;if(!n)r={type:`Literal`,value:t};else if(t.includes(`.`)){let e=t.split(`.`),n=-1,i;for(;++n<e.length;){let t=S(e[n])?{type:`Identifier`,name:e[n]}:{type:`Literal`,value:e[n]};i=i?{type:`MemberExpression`,object:i,property:t,computed:!!(n&&t.type===`Literal`),optional:!1}:t}r=i}else r=S(t)&&!/^[a-z]/.test(t)?{type:`Identifier`,name:t}:{type:`Literal`,value:t};if(r.type===`Literal`){let t=r.value;return mn.call(e.components,t)?e.components[t]:t}if(e.evaluater)return e.evaluater.evaluateExpression(r);gr(e)}function gr(e,t){let n=new pn("Cannot handle MDX estrees without `createEvaluater`",{ancestors:e.ancestors,place:t,ruleId:`mdx-estree`,source:`hast-util-to-jsx-runtime`});throw n.file=e.filePath||void 0,n.url=nr+`#cannot-handle-mdx-estrees-without-createevaluater`,n}function _r(e){let t={},n;for(n in e)mn.call(e,n)&&(t[ei(n)]=e[n]);return t}function ei(e){if(e.slice(0,2)===`--`)return e;let t=e.replace(gn,ti);return t.slice(0,3)===`ms-`&&(t=`-`+t),t}function ti(e){return`-`+e.toLowerCase()}function ni(e,t){return t.toUpperCase()}var ri={action:[`form`],cite:[`blockquote`,`del`,`ins`,`q`],data:[`object`],formAction:[`button`,`input`],href:[`a`,`area`,`base`,`link`],icon:[`menuitem`],itemId:null,manifest:[`html`],ping:[`a`,`area`],poster:[`video`],src:[`audio`,`embed`,`iframe`,`img`,`input`,`script`,`source`,`track`,`video`]},ii={};function ai(e,t){let n=t||ii;return oi(e,typeof n.includeImageAlt!=`boolean`||n.includeImageAlt,typeof n.includeHtml!=`boolean`||n.includeHtml)}function oi(e,t,n){if(e&&typeof e==`object`){if(`value`in e)return e.type===`html`&&!n?``:e.value;if(t&&`alt`in e&&e.alt)return e.alt;if(`children`in e)return si(e.children,t,n)}return Array.isArray(e)?si(e,t,n):``}function si(e,t,n){let r=[],i=-1;for(;++i<e.length;)r[i]=oi(e[i],t,n);return r.join(``)}var ci=document.createElement(`i`);function li(e){let t=`&`+e+`;`;ci.innerHTML=t;let n=ci.textContent;return n.charCodeAt(n.length-1)===59&&e!==`semi`?!1:n!==t&&n}function P(e,t,n,r){let i=e.length,a=0,o;if(t=t<0?-t>i?0:i+t:t>i?i:t,n=n>0?n:0,r.length<1e4)(o=Array.from(r)).unshift(t,n),e.splice(...o);else for(n&&e.splice(t,n);a<r.length;)(o=r.slice(a,a+1e4)).unshift(t,0),e.splice(...o),a+=1e4,t+=1e4}function F(e,t){return e.length>0?(P(e,e.length,0,t),e):t}var ui={}.hasOwnProperty;function di(e){let t={},n=-1;for(;++n<e.length;)fi(t,e[n]);return t}function fi(e,t){let n;for(n in t){let r=(ui.call(e,n)?e[n]:void 0)||(e[n]={}),i=t[n],a;if(i)for(a in i){ui.call(r,a)||(r[a]=[]);let e=i[a];pi(r[a],Array.isArray(e)?e:e?[e]:[])}}}function pi(e,t){let n=-1,r=[];for(;++n<t.length;)(t[n].add===`after`?e:r).push(t[n]);P(e,0,0,r)}function mi(e,t){let n=Number.parseInt(e,t);return n<9||n===11||n>13&&n<32||n>126&&n<160||n>55295&&n<57344||n>64975&&n<65008||(n&65535)==65535||(n&65535)==65534||n>1114111?`�`:String.fromCodePoint(n)}function I(e){return e.replace(/[\t\n\r ]+/g,` `).replace(/^ | $/g,``).toLowerCase().toUpperCase()}var L=H(/[A-Za-z]/),R=H(/[\dA-Za-z]/),hi=H(/[#-'*+\--9=?A-Z^-~]/);function gi(e){return e!==null&&(e<32||e===127)}var _i=H(/\d/),ea=H(/[\dA-Fa-f]/),ta=H(/[!-/:-@[-`{-~]/);function z(e){return e!==null&&e<-2}function B(e){return e!==null&&(e<0||e===32)}function V(e){return e===-2||e===-1||e===32}var na=H(/\p{P}|\p{S}/u),ra=H(/\s/);function H(e){return function(t){return t!==null&&t>-1&&e.test(String.fromCharCode(t))}}function ia(e){let t=[],n=-1,r=0,i=0;for(;++n<e.length;){let a=e.charCodeAt(n),o=``;if(a===37&&R(e.charCodeAt(n+1))&&R(e.charCodeAt(n+2)))i=2;else if(a<128)/[!#$&-;=?-Z_a-z~]/.test(String.fromCharCode(a))||(o=String.fromCharCode(a));else if(a>55295&&a<57344){let t=e.charCodeAt(n+1);a<56320&&t>56319&&t<57344?(o=String.fromCharCode(a,t),i=1):o=`�`}else o=String.fromCharCode(a);o&&=(t.push(e.slice(r,n),encodeURIComponent(o)),r=n+i+1,``),i&&=(n+=i,0)}return t.join(``)+e.slice(r)}function U(e,t,n,r){let i=r?r-1:1/0,a=0;return function(r){return V(r)?(e.enter(n),o(r)):t(r)};function o(r){return V(r)&&a++<i?(e.consume(r),o):(e.exit(n),t(r))}}function aa(e,t,n,r,i,a){let o=0;return function(t){return a>0&&V(t)?(e.enter(r),s(t)):c(t)};function s(t){return V(t)&&o<a?(e.consume(t),o++,s):(e.exit(r),c(t))}function c(e){return o>=i?t(e):n(e)}}var oa={tokenize:function(e){let t=e.attempt(this.parser.constructs.contentInitial,function(n){if(n===null)e.consume(n);else return e.enter(`lineEnding`),e.consume(n),e.exit(`lineEnding`),U(e,t,`linePrefix`)},function(t){return e.enter(`paragraph`),r(t)}),n;return t;function r(t){let r=e.enter(`chunkText`,{contentType:`text`,previous:n});return n&&(n.next=r),n=r,i(t)}function i(t){if(t===null)e.exit(`chunkText`),e.exit(`paragraph`),e.consume(t);else return z(t)?(e.consume(t),e.exit(`chunkText`),r):(e.consume(t),i)}}},sa=class{constructor(){this.index=new Map,this.map=[]}add(e,t,n){ca(this,e,t,n,!1)}addBefore(e,t,n){ca(this,e,t,n,!0)}consume(e){if(this.map.sort(function(e,t){return e[0]-t[0]}),this.map.length===0)return;let t=this.map.length,n=[];for(;t>0;)--t,n.push(e.slice(this.map[t][0]+this.map[t][1]),this.map[t][2]),e.length=this.map[t][0];n.push(e.slice()),e.length=0;let r=n.pop();for(;r;){for(let t of r)e.push(t);r=n.pop()}this.map.length=0,this.index.clear()}};function ca(e,t,n,r,i){if(n===0&&r.length===0)return;let a=e.index.get(t);if(a){a[1]+=n,i?(r.push(...a[2]),a[2]=r):a[2].push(...r);return}let o=[t,n,r];e.map.push(o),e.index.set(t,o)}var la={tokenize:function(e){let t=this,n=[],r=0,i,a,o;return s;function s(i){if(r<n.length){let a=n[r];return t.containerState=a[1],e.attempt(a[0].continuation,c,l)(i)}return l(i)}function c(e){if(r++,t.containerState._closeFlow){t.containerState._closeFlow=void 0,i&&v();let n=t.events.length,a=n,o;for(;a--;)if(t.events[a][0]===`exit`&&t.events[a][1].type===`chunkFlow`){o=t.events[a][1].end;break}_(r);let s=n;for(;s<t.events.length;)t.events[s][1].end={...o},s++;let c=new sa;return c.add(a+1,0,t.events.slice(n)),c.add(n,s-n,[]),c.consume(t.events),l(e)}return s(e)}function l(a){if(r===n.length){if(!i)return f(a);if(i.currentConstruct&&i.currentConstruct.concrete)return m(a);t.interrupt=!(!i.currentConstruct||i._gfmTableDynamicInterruptHack)}return t.containerState={},e.check(ua,u,d)(a)}function u(e){return i&&v(),_(r),f(e)}function d(e){return t.parser.lazy[t.now().line]=r!==n.length,o=t.now().offset,m(e)}function f(n){return t.containerState={},e.attempt(ua,p,m)(n)}function p(e){return r++,n.push([t.currentConstruct,t.containerState]),f(e)}function m(n){if(n===null)i&&v(),_(0),e.consume(n);else return i||=t.parser.flow(t.now()),e.enter(`chunkFlow`,{_tokenizer:i,contentType:`flow`,previous:a}),h(n)}function h(n){if(n===null)g(e.exit(`chunkFlow`),!0),_(0),e.consume(n);else return z(n)?(e.consume(n),g(e.exit(`chunkFlow`)),r=0,t.interrupt=void 0,s):(e.consume(n),h)}function g(e,n){let s=t.sliceStream(e);if(n&&s.push(null),e.previous=a,a&&(a.next=e),a=e,i.defineSkip(e.start),i.write(s),t.parser.lazy[e.start.line]){let e=i.events.length;for(;e--;)if(i.events[e][1].start.offset<o&&(!i.events[e][1].end||i.events[e][1].end.offset>o))return;let n=t.events.length,a=n,s,c;for(;a--;)if(t.events[a][0]===`exit`&&t.events[a][1].type===`chunkFlow`){if(s){c=t.events[a][1].end;break}s=!0}for(_(r),e=n;e<t.events.length;)t.events[e][1].end={...c},e++;let l=new sa;l.add(a+1,0,t.events.slice(n)),l.add(n,e-n,[]),l.consume(t.events)}}function _(r){let i=n.length;for(;i-->r;){let r=n[i];t.containerState=r[1],r[0].exit.call(t,e)}n.length=r}function v(){i.write([null]),a=void 0,i=void 0,t.containerState._closeFlow=void 0}}},ua={tokenize:function(e,t,n){return U(e,e.attempt(this.parser.constructs.document,t,n),`linePrefix`,this.parser.constructs.disable.null.includes(`codeIndented`)?void 0:4)}};function W(e){if(e===null||B(e)||ra(e))return 1;if(na(e))return 2}function da(e,t,n){let r=[],i=-1;for(;++i<e.length;){let a=e[i].resolveAll;a&&!r.includes(a)&&(t=a(t,n),r.push(a))}return t}var fa={name:`attention`,resolveAll:function(e,t){let n=-1,r;for(;++n<e.length;)if(e[n][0]===`enter`&&e[n][1].type===`attentionSequence`&&e[n][1]._close){let i=n;for(;i--;)if(e[i][0]===`exit`&&e[i][1].type===`attentionSequence`&&e[i][1]._open&&t.sliceSerialize(e[i][1]).charCodeAt(0)===t.sliceSerialize(e[n][1]).charCodeAt(0)){if((e[i][1]._close||e[n][1]._open)&&(e[n][1].end.offset-e[n][1].start.offset)%3&&!((e[i][1].end.offset-e[i][1].start.offset+e[n][1].end.offset-e[n][1].start.offset)%3))continue;let a=e[i][1].end.offset-e[i][1].start.offset>1&&e[n][1].end.offset-e[n][1].start.offset>1?2:1,o={...e[i][1].end},s={...e[n][1].start};pa(o,-a),pa(s,a);let c={type:a>1?`strongSequence`:`emphasisSequence`,start:o,end:{...e[i][1].end}},l={type:a>1?`strongSequence`:`emphasisSequence`,start:{...e[n][1].start},end:s},u={type:a>1?`strongText`:`emphasisText`,start:{...e[i][1].end},end:{...e[n][1].start}},d={type:a>1?`strong`:`emphasis`,start:{...c.start},end:{...l.end}};e[i][1].end={...c.start},e[n][1].start={...l.end},r=[],e[i][1].end.offset-e[i][1].start.offset&&(r=F(r,[[`enter`,e[i][1],t],[`exit`,e[i][1],t]])),r=F(r,[[`enter`,d,t],[`enter`,c,t],[`exit`,c,t],[`enter`,u,t]]),r=F(r,da(t.parser.constructs.insideSpan.null,e.slice(i+1,n),t)),r=F(r,[[`exit`,u,t],[`enter`,l,t],[`exit`,l,t],[`exit`,d,t]]);let f=0;e[n][1].end.offset-e[n][1].start.offset&&(f=2,r=F(r,[[`enter`,e[n][1],t],[`exit`,e[n][1],t]])),P(e,i-1,n-i+3,r),n=i+r.length-f-2;break}}for(n=-1;++n<e.length;)e[n][1].type===`attentionSequence`&&(e[n][1].type=`data`);return e},tokenize:function(e,t){let n=this.parser.constructs.attentionMarkers.null,r=this.previous,i=W(r),a;return function(t){return a=t,e.enter(`attentionSequence`),o(t)};function o(s){if(s===a)return e.consume(s),o;let c=e.exit(`attentionSequence`),l=W(s),u=!l||l===2&&i||n.includes(s)&&s!==42&&s!==95,d=!i||i===2&&l||n.includes(r)&&r!==42&&r!==95;return c._open=!!(a===42?u:u&&(i||!d)),c._close=!!(a===42?d:d&&(l||!u)),t(s)}}};function pa(e,t){e.column+=t,e.offset+=t,e._bufferIndex+=t}var ma={name:`autolink`,tokenize:function(e,t,n){let r=0;return function(t){return e.enter(`autolink`),e.enter(`autolinkMarker`),e.consume(t),e.exit(`autolinkMarker`),e.enter(`autolinkProtocol`),i};function i(t){return L(t)?(e.consume(t),a):t===64?n(t):c(t)}function a(e){return e===43||e===45||e===46||R(e)?(r=1,o(e)):c(e)}function o(t){return t===58?(e.consume(t),r=0,s):(t===43||t===45||t===46||R(t))&&r++<32?(e.consume(t),o):(r=0,c(t))}function s(r){return r===62?(e.exit(`autolinkProtocol`),e.enter(`autolinkMarker`),e.consume(r),e.exit(`autolinkMarker`),e.exit(`autolink`),t):r===null||r===32||r===60||gi(r)?n(r):(e.consume(r),s)}function c(t){return t===64?(e.consume(t),l):hi(t)?(e.consume(t),c):n(t)}function l(e){return R(e)?u(e):n(e)}function u(n){return n===46?(e.consume(n),r=0,l):n===62?(e.exit(`autolinkProtocol`).type=`autolinkEmail`,e.enter(`autolinkMarker`),e.consume(n),e.exit(`autolinkMarker`),e.exit(`autolink`),t):d(n)}function d(t){if((t===45||R(t))&&r++<63){let n=t===45?d:u;return e.consume(t),n}return n(t)}}},ha={partial:!0,tokenize:function(e,t,n){return function(t){return V(t)?U(e,r,`linePrefix`)(t):r(t)};function r(e){return e===null||z(e)?t(e):n(e)}}},ga={continuation:{tokenize:function(e,t,n){let r=this;return function(t){return V(t)?U(e,i,`linePrefix`,r.parser.constructs.disable.null.includes(`codeIndented`)?void 0:4)(t):i(t)};function i(r){return e.attempt(ga,t,n)(r)}}},exit:function(e){e.exit(`blockQuote`)},name:`blockQuote`,tokenize:function(e,t,n){let r=this;return function(t){if(t===62){let n=r.containerState;return n.open||=(e.enter(`blockQuote`,{_container:!0}),!0),e.enter(`blockQuotePrefix`),e.enter(`blockQuoteMarker`),e.consume(t),e.exit(`blockQuoteMarker`),i}return n(t)};function i(n){return V(n)?(e.enter(`blockQuotePrefixWhitespace`),e.consume(n),e.exit(`blockQuotePrefixWhitespace`),e.exit(`blockQuotePrefix`),t):(e.exit(`blockQuotePrefix`),t(n))}}},_a={name:`characterEscape`,tokenize:function(e,t,n){return function(t){return e.enter(`characterEscape`),e.enter(`escapeMarker`),e.consume(t),e.exit(`escapeMarker`),r};function r(r){return ta(r)?(e.enter(`characterEscapeValue`),e.consume(r),e.exit(`characterEscapeValue`),e.exit(`characterEscape`),t):n(r)}}},eo={name:`characterReference`,tokenize:function(e,t,n){let r=this,i=0,a,o;return function(t){return e.enter(`characterReference`),e.enter(`characterReferenceMarker`),e.consume(t),e.exit(`characterReferenceMarker`),s};function s(t){return t===35?(e.enter(`characterReferenceMarkerNumeric`),e.consume(t),e.exit(`characterReferenceMarkerNumeric`),c):(e.enter(`characterReferenceValue`),a=31,o=R,l(t))}function c(t){return t===88||t===120?(e.enter(`characterReferenceMarkerHexadecimal`),e.consume(t),e.exit(`characterReferenceMarkerHexadecimal`),e.enter(`characterReferenceValue`),a=6,o=ea,l):(e.enter(`characterReferenceValue`),a=7,o=_i,l(t))}function l(s){if(s===59&&i){let i=e.exit(`characterReferenceValue`);return o===R&&!li(r.sliceSerialize(i))?n(s):(e.enter(`characterReferenceMarker`),e.consume(s),e.exit(`characterReferenceMarker`),e.exit(`characterReference`),t)}return o(s)&&i++<a?(e.consume(s),l):n(s)}}},to={partial:!0,tokenize:function(e,t,n){let r=this;return function(t){return t===null?n(t):(e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),i)};function i(e){return r.parser.lazy[r.now().line]?n(e):t(e)}}},no={concrete:!0,name:`codeFenced`,tokenize:function(e,t,n){let r=this,i={partial:!0,tokenize:function(e,t,n){let i=0;return function(t){return e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),a};function a(t){return e.enter(`codeFencedFence`),V(t)?U(e,c,`linePrefix`,r.parser.constructs.disable.null.includes(`codeIndented`)?void 0:4)(t):c(t)}function c(t){return t===s?(e.enter(`codeFencedFenceSequence`),l(t)):n(t)}function l(t){return t===s?(i++,e.consume(t),l):i>=o?(e.exit(`codeFencedFenceSequence`),V(t)?U(e,u,`whitespace`)(t):u(t)):n(t)}function u(r){return r===null||z(r)?(e.exit(`codeFencedFence`),t(r)):n(r)}}},a=0,o=0,s;return function(e){return c(e)};function c(t){let n=r.events[r.events.length-1];return a=n&&n[1].type===`linePrefix`?n[2].sliceSerialize(n[1],!0).length:0,s=t,e.enter(`codeFenced`),e.enter(`codeFencedFence`),e.enter(`codeFencedFenceSequence`),l(t)}function l(t){return t===s?(o++,e.consume(t),l):o<3?n(t):(e.exit(`codeFencedFenceSequence`),V(t)?U(e,u,`whitespace`)(t):u(t))}function u(n){return n===null||z(n)?(e.exit(`codeFencedFence`),r.interrupt?t(n):e.check(to,m,y)(n)):(e.enter(`codeFencedFenceInfo`),e.enter(`chunkString`,{contentType:`string`}),d(n))}function d(t){return t===null||z(t)?(e.exit(`chunkString`),e.exit(`codeFencedFenceInfo`),u(t)):V(t)?(e.exit(`chunkString`),e.exit(`codeFencedFenceInfo`),U(e,f,`whitespace`)(t)):t===96&&t===s?n(t):(e.consume(t),d)}function f(t){return t===null||z(t)?u(t):(e.enter(`codeFencedFenceMeta`),e.enter(`chunkString`,{contentType:`string`}),p(t))}function p(t){return t===null||z(t)?(e.exit(`chunkString`),e.exit(`codeFencedFenceMeta`),u(t)):t===96&&t===s?n(t):(e.consume(t),p)}function m(t){return e.attempt(i,y,h)(t)}function h(t){return e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),g}function g(t){return a>0&&V(t)?U(e,_,`linePrefix`,a+1)(t):_(t)}function _(t){return t===null||z(t)?e.check(to,m,y)(t):(e.enter(`codeFlowValue`),v(t))}function v(t){return t===null||z(t)?(e.exit(`codeFlowValue`),_(t)):(e.consume(t),v)}function y(n){return e.exit(`codeFenced`),t(n)}}},ro={name:`codeIndented`,tokenize:function(e,t,n){return function(t){return e.enter(`codeIndented`),aa(e,r,n,`linePrefix`,4,4)(t)};function r(t){return t===null?a(t):z(t)?e.attempt(io,r,a)(t):(e.enter(`codeFlowValue`),i(t))}function i(t){return t===null||z(t)?(e.exit(`codeFlowValue`),r(t)):(e.consume(t),i)}function a(n){return e.exit(`codeIndented`),t(n)}}},io={partial:!0,tokenize:function(e,t,n){let r=this;return i;function i(o){return r.parser.lazy[r.now().line]?n(o):z(o)?(e.enter(`lineEnding`),e.consume(o),e.exit(`lineEnding`),i):aa(e,t,a,`linePrefix`,4,4)(o)}function a(e){return z(e)?i(e):n(e)}}},ao={name:`codeText`,previous:function(e){return e!==96||this.events[this.events.length-1][1].type===`characterEscape`},resolve:function(e){let t=e.length-4,n=3,r,i;if((e[n][1].type===`lineEnding`||e[n][1].type===`space`)&&(e[t][1].type===`lineEnding`||e[t][1].type===`space`)){for(r=n;++r<t;)if(e[r][1].type===`codeTextData`){e[n][1].type=`codeTextPadding`,e[t][1].type=`codeTextPadding`,n+=2,t-=2;break}}for(r=n-1,t++;++r<=t;)i===void 0?r!==t&&e[r][1].type!==`lineEnding`&&(i=r):(r===t||e[r][1].type===`lineEnding`)&&(e[i][1].type=`codeTextData`,r!==i+2&&(e[i][1].end=e[r-1][1].end,e.splice(i+2,r-i-2),t-=r-i-2,r=i+2),i=void 0);return e},tokenize:function(e,t,n){let r=0,i,a;return function(t){return e.enter(`codeText`),e.enter(`codeTextSequence`),o(t)};function o(t){return t===96?(e.consume(t),r++,o):(e.exit(`codeTextSequence`),s(t))}function s(t){return t===null?n(t):t===32?(e.enter(`space`),e.consume(t),e.exit(`space`),s):t===96?(a=e.enter(`codeTextSequence`),i=0,l(t)):z(t)?(e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),s):(e.enter(`codeTextData`),c(t))}function c(t){return t===null||t===32||t===96||z(t)?(e.exit(`codeTextData`),s(t)):(e.consume(t),c)}function l(n){return n===96?(e.consume(n),i++,l):i===r?(e.exit(`codeTextSequence`),e.exit(`codeText`),t(n)):(a.type=`codeTextData`,c(n))}}},oo=class{constructor(e){this.left=e?[...e]:[],this.right=[]}get(e){if(e<0||e>=this.left.length+this.right.length)throw RangeError("Cannot access index `"+e+"` in a splice buffer of size `"+(this.left.length+this.right.length)+"`");return e<this.left.length?this.left[e]:this.right[this.right.length-e+this.left.length-1]}get length(){return this.left.length+this.right.length}shift(){return this.setCursor(0),this.right.pop()}slice(e,t){let n=t??1/0;return n<this.left.length?this.left.slice(e,n):e>this.left.length?this.right.slice(this.right.length-n+this.left.length,this.right.length-e+this.left.length).reverse():this.left.slice(e).concat(this.right.slice(this.right.length-n+this.left.length).reverse())}splice(e,t,n){let r=t||0;this.setCursor(Math.trunc(e));let i=this.right.splice(this.right.length-r,1/0);return n&&so(this.left,n),i.reverse()}pop(){return this.setCursor(1/0),this.left.pop()}push(e){this.setCursor(1/0),this.left.push(e)}pushMany(e){this.setCursor(1/0),so(this.left,e)}unshift(e){this.setCursor(0),this.right.push(e)}unshiftMany(e){this.setCursor(0),so(this.right,e.reverse())}setCursor(e){if(!(e===this.left.length||e>this.left.length&&this.right.length===0||e<0&&this.left.length===0)){if(e<this.left.length){let t=this.left.splice(e,1/0);so(this.right,t.reverse())}else{let t=this.right.splice(this.left.length+this.right.length-e,1/0);so(this.left,t.reverse())}}}};function so(e,t){let n=0;if(t.length<1e4)e.push(...t);else for(;n<t.length;)e.push(...t.slice(n,n+1e4)),n+=1e4}function co(e){let t={},n=-1,r,i,a,o,s,c,l,u=new oo(e);for(;++n<u.length;){for(;n in t;)n=t[n];if(r=u.get(n),n&&r[1].type===`chunkFlow`&&u.get(n-1)[1].type===`listItemPrefix`&&(c=r[1]._tokenizer.events,(a=0)<c.length&&c[a][1].type===`lineEndingBlank`&&(a+=2),a<c.length&&c[a][1].type===`content`))for(;++a<c.length&&c[a][1].type!==`content`;)c[a][1].type===`chunkText`&&(c[a][1]._isInFirstContentOfListItem=!0,a++);if(r[0]===`enter`)r[1].contentType&&(Object.assign(t,lo(u,n)),n=t[n],l=!0);else if(r[1]._container){for(a=n,i=void 0;a--;)if((o=u.get(a))[1].type===`lineEnding`||o[1].type===`lineEndingBlank`)o[0]===`enter`&&(i&&(u.get(i)[1].type=`lineEndingBlank`),o[1].type=`lineEnding`,i=a);else if(o[1].type!==`linePrefix`&&o[1].type!==`listItemIndent`)break;i&&(r[1].end={...u.get(i)[1].start},(s=u.slice(i,n)).unshift(r),u.splice(i,n-i+1,s))}}return P(e,0,1/0,u.slice(0)),!l}function lo(e,t){let n=e.get(t)[1],r=e.get(t)[2],i=t-1,a=[],o=n._tokenizer;o||(o=r.parser[n.contentType](n.start),n._contentTypeTextTrailing&&(o._contentTypeTextTrailing=!0));let s=o.events,c=[],l={},u,d,f=-1,p=n,m=0,h=0,g=[h];for(;p;){for(;e.get(++i)[1]!==p;);a.push(i),p._tokenizer||(u=r.sliceStream(p),p.next||u.push(null),d&&o.defineSkip(p.start),p._isInFirstContentOfListItem&&(o._gfmTasklistFirstContentOfListItem=!0),o.write(u),p._isInFirstContentOfListItem&&(o._gfmTasklistFirstContentOfListItem=void 0)),d=p,p=p.next}for(p=n;++f<s.length;)s[f][0]===`exit`&&s[f-1][0]===`enter`&&s[f][1].type===s[f-1][1].type&&s[f][1].start.line!==s[f][1].end.line&&(h=f+1,g.push(h),p._tokenizer=void 0,p.previous=void 0,p=p.next);for(o.events=[],p?(p._tokenizer=void 0,p.previous=void 0):g.pop(),f=g.length;f--;){let t=s.slice(g[f],g[f+1]),n=a.pop();c.push([n,n+t.length-1]),e.splice(n,2,t)}for(c.reverse(),f=-1;++f<c.length;)l[m+c[f][0]]=m+c[f][1],m+=c[f][1]-c[f][0]-1;return l}var uo={resolve:function(e){return co(e),e},tokenize:function(e,t){let n;return function(t){return e.enter(`content`),n=e.enter(`chunkContent`,{contentType:`content`}),r(t)};function r(t){return t===null?i(t):z(t)?e.check(fo,a,i)(t):(e.consume(t),r)}function i(n){return e.exit(`chunkContent`),e.exit(`content`),t(n)}function a(t){return e.consume(t),e.exit(`chunkContent`),n.next=e.enter(`chunkContent`,{contentType:`content`,previous:n}),n=n.next,r}}},fo={partial:!0,tokenize:function(e,t,n){let r=this;return function(t){return e.exit(`chunkContent`),e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),U(e,i,`linePrefix`)};function i(i){if(i===null||z(i))return n(i);let a=r.events[r.events.length-1];return!r.parser.constructs.disable.null.includes(`codeIndented`)&&a&&a[1].type===`linePrefix`&&a[2].sliceSerialize(a[1],!0).length>=4?t(i):e.interrupt(r.parser.constructs.flow,n,t)(i)}}};function po(e,t,n,r,i,a,o,s,c){let l=c||1/0,u=0;return function(t){return t===60?(e.enter(r),e.enter(i),e.enter(a),e.consume(t),e.exit(a),d):t===null||t===32||t===41||gi(t)?n(t):(e.enter(r),e.enter(o),e.enter(s),e.enter(`chunkString`,{contentType:`string`}),m(t))};function d(n){return n===62?(e.enter(a),e.consume(n),e.exit(a),e.exit(i),e.exit(r),t):(e.enter(s),e.enter(`chunkString`,{contentType:`string`}),f(n))}function f(t){return t===62?(e.exit(`chunkString`),e.exit(s),d(t)):t===null||t===60||z(t)?n(t):(e.consume(t),t===92?p:f)}function p(t){return t===60||t===62||t===92?(e.consume(t),f):f(t)}function m(i){return!u&&(i===null||i===41||B(i))?(e.exit(`chunkString`),e.exit(s),e.exit(o),e.exit(r),t(i)):u<l&&i===40?(e.consume(i),u++,m):i===41?(e.consume(i),u--,m):i===null||i===32||i===40||gi(i)?n(i):(e.consume(i),i===92?h:m)}function h(t){return t===40||t===41||t===92?(e.consume(t),m):m(t)}}function mo(e,t,n,r,i,a){let o=this,s=0,c;return function(t){return e.enter(r),e.enter(i),e.consume(t),e.exit(i),e.enter(a),l};function l(d){return s>999||d===null||d===91||d===93&&!c||d===94&&!s&&`_hiddenFootnoteSupport`in o.parser.constructs?n(d):d===93?(e.exit(a),e.enter(i),e.consume(d),e.exit(i),e.exit(r),t):z(d)?(e.enter(`lineEnding`),e.consume(d),e.exit(`lineEnding`),l):(e.enter(`chunkString`,{contentType:`string`}),u(d))}function u(t){return t===null||t===91||t===93||z(t)||s++>999?(e.exit(`chunkString`),l(t)):(e.consume(t),c||=!V(t),t===92?d:u)}function d(t){return t===91||t===92||t===93?(e.consume(t),s++,u):u(t)}}function ho(e,t,n,r,i,a){let o;return function(t){return t===34||t===39||t===40?(e.enter(r),e.enter(i),e.consume(t),e.exit(i),o=t===40?41:t,s):n(t)};function s(n){return n===o?(e.enter(i),e.consume(n),e.exit(i),e.exit(r),t):(e.enter(a),c(n))}function c(t){return t===o?(e.exit(a),s(o)):t===null?n(t):z(t)?(e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),U(e,c,`linePrefix`)):(e.enter(`chunkString`,{contentType:`string`}),l(t))}function l(t){return t===o||t===null||z(t)?(e.exit(`chunkString`),c(t)):(e.consume(t),t===92?u:l)}function u(t){return t===o||t===92?(e.consume(t),l):l(t)}}function go(e,t){let n;return r;function r(i){return z(i)?(e.enter(`lineEnding`),e.consume(i),e.exit(`lineEnding`),n=!0,r):V(i)?U(e,r,n?`linePrefix`:`lineSuffix`)(i):t(i)}}var _o={name:`definition`,tokenize:function(e,t,n){let r=this,i;return function(t){return e.enter(`definition`),function(t){return mo.call(r,e,a,n,`definitionLabel`,`definitionLabelMarker`,`definitionLabelString`)(t)}(t)};function a(t){return i=I(r.sliceSerialize(r.events[r.events.length-1][1]).slice(1,-1)),t===58?(e.enter(`definitionMarker`),e.consume(t),e.exit(`definitionMarker`),o):n(t)}function o(t){return B(t)?go(e,s)(t):s(t)}function s(t){return po(e,c,n,`definitionDestination`,`definitionDestinationLiteral`,`definitionDestinationLiteralMarker`,`definitionDestinationRaw`,`definitionDestinationString`)(t)}function c(t){return e.attempt(es,l,l)(t)}function l(t){return V(t)?U(e,u,`whitespace`)(t):u(t)}function u(a){return a===null||z(a)?(e.exit(`definition`),r.parser.defined.push(i),t(a)):n(a)}}},es={partial:!0,tokenize:function(e,t,n){return function(t){return B(t)?go(e,r)(t):n(t)};function r(t){return ho(e,i,n,`definitionTitle`,`definitionTitleMarker`,`definitionTitleString`)(t)}function i(t){return V(t)?U(e,a,`whitespace`)(t):a(t)}function a(e){return e===null||z(e)?t(e):n(e)}}},ts={name:`hardBreakEscape`,tokenize:function(e,t,n){return function(t){return e.enter(`hardBreakEscape`),e.consume(t),r};function r(r){return z(r)?(e.exit(`hardBreakEscape`),t(r)):n(r)}}},ns={name:`headingAtx`,resolve:function(e,t){let n=e.length-2,r=3;if(e[r][1].type===`whitespace`&&(r+=2),n-2>r&&e[n][1].type===`whitespace`&&(n-=2),e[n][1].type===`atxHeadingSequence`&&(r===n-1||n-4>r&&e[n-2][1].type===`whitespace`)&&(n-=r+1===n?2:4),n>r){let i={type:`atxHeadingText`,start:e[r][1].start,end:e[n][1].end},a={type:`chunkText`,start:e[r][1].start,end:e[n][1].end,contentType:`text`};P(e,r,n-r+1,[[`enter`,i,t],[`enter`,a,t],[`exit`,a,t],[`exit`,i,t]])}return e},tokenize:function(e,t,n){let r=0;return function(t){return e.enter(`atxHeading`),function(t){return e.enter(`atxHeadingSequence`),i(t)}(t)};function i(t){return t===35&&r++<6?(e.consume(t),i):t===null||B(t)?(e.exit(`atxHeadingSequence`),a(t)):n(t)}function a(n){return n===35?(e.enter(`atxHeadingSequence`),o(n)):n===null||z(n)?(e.exit(`atxHeading`),t(n)):V(n)?U(e,a,`whitespace`)(n):(e.enter(`atxHeadingText`),s(n))}function o(t){return t===35?(e.consume(t),o):(e.exit(`atxHeadingSequence`),a(t))}function s(t){return t===null||t===35||B(t)?(e.exit(`atxHeadingText`),a(t)):(e.consume(t),s)}}},rs=`address.article.aside.base.basefont.blockquote.body.caption.center.col.colgroup.dd.details.dialog.dir.div.dl.dt.fieldset.figcaption.figure.footer.form.frame.frameset.h1.h2.h3.h4.h5.h6.head.header.hr.html.iframe.legend.li.link.main.menu.menuitem.nav.noframes.ol.optgroup.option.p.param.search.section.summary.table.tbody.td.tfoot.th.thead.title.tr.track.ul`.split(`.`),is=[`pre`,`script`,`style`,`textarea`],as={concrete:!0,name:`htmlFlow`,resolveTo:function(e){let t=e.length;for(;t--&&(e[t][0]!==`enter`||e[t][1].type!==`htmlFlow`););return t>1&&e[t-2][1].type===`linePrefix`&&(e[t][1].start=e[t-2][1].start,e[t+1][1].start=e[t-2][1].start,e.splice(t-2,2)),e},tokenize:function(e,t,n){let r=this,i,a,o,s,c;return function(t){return function(t){return e.enter(`htmlFlow`),e.enter(`htmlFlowData`),e.consume(t),l}(t)};function l(s){return s===33?(e.consume(s),u):s===47?(e.consume(s),a=!0,p):s===63?(e.consume(s),i=3,r.interrupt?t:A):L(s)?(e.consume(s),o=String.fromCharCode(s),m):n(s)}function u(a){return a===45?(e.consume(a),i=2,d):a===91?(e.consume(a),i=5,s=0,f):L(a)?(e.consume(a),i=4,r.interrupt?t:A):n(a)}function d(i){return i===45?(e.consume(i),r.interrupt?t:A):n(i)}function f(i){return i===`CDATA[`.charCodeAt(s++)?(e.consume(i),s===6?r.interrupt?t:T:f):n(i)}function p(t){return L(t)?(e.consume(t),o=String.fromCharCode(t),m):n(t)}function m(s){if(s===null||s===47||s===62||B(s)){let c=s===47,l=o.toLowerCase();return!c&&!a&&is.includes(l)?(i=1,r.interrupt?t(s):T(s)):rs.includes(o.toLowerCase())?(i=6,c?(e.consume(s),h):r.interrupt?t(s):T(s)):(i=7,r.interrupt&&!r.parser.lazy[r.now().line]?n(s):a?g(s):_(s))}return s===45||R(s)?(e.consume(s),o+=String.fromCharCode(s),m):n(s)}function h(i){return i===62?(e.consume(i),r.interrupt?t:T):n(i)}function g(t){return V(t)?(e.consume(t),g):C(t)}function _(t){return t===47?(e.consume(t),C):t===58||t===95||L(t)?(e.consume(t),v):V(t)?(e.consume(t),_):C(t)}function v(t){return t===45||t===46||t===58||t===95||R(t)?(e.consume(t),v):y(t)}function y(t){return t===61?(e.consume(t),b):V(t)?(e.consume(t),y):_(t)}function b(t){return t===null||t===60||t===61||t===62||t===96?n(t):t===34||t===39?(e.consume(t),c=t,x):V(t)?(e.consume(t),b):S(t)}function x(t){return t===c?(e.consume(t),c=null,ee):t===null||z(t)?n(t):(e.consume(t),x)}function S(t){return t===null||t===34||t===39||t===47||t===60||t===61||t===62||t===96||B(t)?y(t):(e.consume(t),S)}function ee(e){return e===47||e===62||V(e)?_(e):n(e)}function C(t){return t===62?(e.consume(t),w):n(t)}function w(t){return t===null||z(t)?T(t):V(t)?(e.consume(t),w):n(t)}function T(t){return t===45&&i===2?(e.consume(t),ne):t===60&&i===1?(e.consume(t),O):t===62&&i===4?(e.consume(t),j):t===63&&i===3?(e.consume(t),A):t===93&&i===5?(e.consume(t),re):z(t)&&(i===6||i===7)?(e.exit(`htmlFlowData`),e.check(os,M,E)(t)):t===null||z(t)?(e.exit(`htmlFlowData`),E(t)):(e.consume(t),T)}function E(t){return e.check(to,D,M)(t)}function D(t){return e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),te}function te(t){return t===null||z(t)?E(t):(e.enter(`htmlFlowData`),T(t))}function ne(t){return t===45?(e.consume(t),A):T(t)}function O(t){return t===47?(e.consume(t),o=``,k):T(t)}function k(t){if(t===62){let n=o.toLowerCase();return is.includes(n)?(e.consume(t),j):T(t)}return L(t)&&o.length<8?(e.consume(t),o+=String.fromCharCode(t),k):T(t)}function re(t){return t===93?(e.consume(t),A):T(t)}function A(t){return t===62?(e.consume(t),j):t===45&&i===2?(e.consume(t),A):T(t)}function j(t){return t===null||z(t)?(e.exit(`htmlFlowData`),M(t)):(e.consume(t),j)}function M(n){return e.exit(`htmlFlow`),t(n)}}},os={partial:!0,tokenize:function(e,t,n){return function(r){return e.enter(`lineEnding`),e.consume(r),e.exit(`lineEnding`),e.attempt(ha,t,n)}}},ss={name:`htmlText`,tokenize:function(e,t,n){let r=this,i,a,o;return function(t){return e.enter(`htmlText`),e.enter(`htmlTextData`),e.consume(t),s};function s(t){return t===33?(e.consume(t),c):t===47?(e.consume(t),b):t===63?(e.consume(t),v):L(t)?(e.consume(t),ee):n(t)}function c(t){return t===45?(e.consume(t),l):t===91?(e.consume(t),a=0,p):L(t)?(e.consume(t),_):n(t)}function l(t){return t===45?(e.consume(t),f):n(t)}function u(t){return t===null?n(t):t===45?(e.consume(t),d):z(t)?(o=u,k(t)):(e.consume(t),u)}function d(t){return t===45?(e.consume(t),f):u(t)}function f(e){return e===62?O(e):e===45?d(e):u(e)}function p(t){return t===`CDATA[`.charCodeAt(a++)?(e.consume(t),a===6?m:p):n(t)}function m(t){return t===null?n(t):t===93?(e.consume(t),h):z(t)?(o=m,k(t)):(e.consume(t),m)}function h(t){return t===93?(e.consume(t),g):m(t)}function g(t){return t===62?O(t):t===93?(e.consume(t),g):m(t)}function _(t){return t===null||t===62?O(t):z(t)?(o=_,k(t)):(e.consume(t),_)}function v(t){return t===null?n(t):t===63?(e.consume(t),y):z(t)?(o=v,k(t)):(e.consume(t),v)}function y(e){return e===62?O(e):v(e)}function b(t){return L(t)?(e.consume(t),x):n(t)}function x(t){return t===45||R(t)?(e.consume(t),x):S(t)}function S(t){return z(t)?(o=S,k(t)):V(t)?(e.consume(t),S):O(t)}function ee(t){return t===45||R(t)?(e.consume(t),ee):t===47||t===62||B(t)?C(t):n(t)}function C(t){return t===47?(e.consume(t),O):t===58||t===95||L(t)?(e.consume(t),w):z(t)?(o=C,k(t)):V(t)?(e.consume(t),C):O(t)}function w(t){return t===45||t===46||t===58||t===95||R(t)?(e.consume(t),w):T(t)}function T(t){return t===61?(e.consume(t),E):z(t)?(o=T,k(t)):V(t)?(e.consume(t),T):C(t)}function E(t){return t===null||t===60||t===61||t===62||t===96?n(t):t===34||t===39?(e.consume(t),i=t,D):z(t)?(o=E,k(t)):V(t)?(e.consume(t),E):(e.consume(t),te)}function D(t){return t===i?(e.consume(t),i=void 0,ne):t===null?n(t):z(t)?(o=D,k(t)):(e.consume(t),D)}function te(t){return t===null||t===34||t===39||t===60||t===61||t===96?n(t):t===47||t===62||B(t)?C(t):(e.consume(t),te)}function ne(e){return e===47||e===62||B(e)?C(e):n(e)}function O(r){return r===62?(e.consume(r),e.exit(`htmlTextData`),e.exit(`htmlText`),t):n(r)}function k(t){return e.exit(`htmlTextData`),e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),re}function re(t){return V(t)?U(e,A,`linePrefix`,r.parser.constructs.disable.null.includes(`codeIndented`)?void 0:4)(t):A(t)}function A(t){return e.enter(`htmlTextData`),o(t)}}},cs={name:`labelEnd`,resolveAll:function(e){let t=-1,n=[];for(;++t<e.length;){let r=e[t][1];if(n.push(e[t]),r.type===`labelImage`||r.type===`labelLink`||r.type===`labelEnd`){let e=r.type===`labelImage`?4:2;r.type=`data`,t+=e}}return e.length!==n.length&&P(e,0,e.length,n),e},resolveTo:function(e,t){let n=e.length,r=0,i,a,o;for(;n--;){let t=e[n][1];if(i){if(t.type===`link`||t.type===`labelLink`&&t._inactive)break;e[n][0]===`enter`&&t.type===`labelLink`&&(t._inactive=!0)}else if(a){if(e[n][0]===`enter`&&(t.type===`labelImage`||t.type===`labelLink`)&&!t._balanced&&(i=n,t.type!==`labelLink`)){r=2;break}}else t.type===`labelEnd`&&(a=n)}let s={type:e[i][1].type===`labelLink`?`link`:`image`,start:{...e[i][1].start},end:{...e[e.length-1][1].end}},c={type:`label`,start:{...e[i][1].start},end:{...e[a][1].end}},l={type:`labelText`,start:{...e[i+r+2][1].end},end:{...e[a-2][1].start}};return o=[[`enter`,s,t],[`enter`,c,t]],o=F(o,e.slice(i+1,i+r+3)),o=F(o,[[`enter`,l,t]]),o=F(o,da(t.parser.constructs.insideSpan.null,e.slice(i+r+4,a-3),t)),o=F(o,[[`exit`,l,t],e[a-2],e[a-1],[`exit`,c,t]]),o=F(o,e.slice(a+1)),o=F(o,[[`exit`,s,t]]),P(e,i,e.length,o),e},tokenize:function(e,t,n){let r=this,i=r._labelStarts,a,o;if(i){for(;i.length>0&&i[i.length-1]._balanced;)i.pop();a=i[i.length-1]}return function(t){return a?a._inactive?u(t):(o=r.parser.defined.includes(I(r.sliceSerialize({start:a.end,end:r.now()}))),e.enter(`labelEnd`),e.enter(`labelMarker`),e.consume(t),e.exit(`labelMarker`),e.exit(`labelEnd`),s):n(t)};function s(t){return t===40?e.attempt(ls,l,o?l:u)(t):t===91?e.attempt(us,l,o?c:u)(t):o?l(t):u(t)}function c(t){return e.attempt(ds,l,u)(t)}function l(e){return i.pop(),t(e)}function u(e){return a._balanced=!0,n(e)}}},ls={tokenize:function(e,t,n){return function(t){return e.enter(`resource`),e.enter(`resourceMarker`),e.consume(t),e.exit(`resourceMarker`),r};function r(t){return B(t)?go(e,i)(t):i(t)}function i(t){return t===41?l(t):po(e,a,o,`resourceDestination`,`resourceDestinationLiteral`,`resourceDestinationLiteralMarker`,`resourceDestinationRaw`,`resourceDestinationString`,32)(t)}function a(t){return B(t)?go(e,s)(t):l(t)}function o(e){return n(e)}function s(t){return t===34||t===39||t===40?ho(e,c,n,`resourceTitle`,`resourceTitleMarker`,`resourceTitleString`)(t):l(t)}function c(t){return B(t)?go(e,l)(t):l(t)}function l(r){return r===41?(e.enter(`resourceMarker`),e.consume(r),e.exit(`resourceMarker`),e.exit(`resource`),t):n(r)}}},us={tokenize:function(e,t,n){let r=this;return function(t){return mo.call(r,e,i,a,`reference`,`referenceMarker`,`referenceString`)(t)};function i(e){return r.parser.defined.includes(I(r.sliceSerialize(r.events[r.events.length-1][1]).slice(1,-1)))?t(e):n(e)}function a(e){return n(e)}}},ds={tokenize:function(e,t,n){return function(t){return e.enter(`reference`),e.enter(`referenceMarker`),e.consume(t),e.exit(`referenceMarker`),r};function r(r){return r===93?(e.enter(`referenceMarker`),e.consume(r),e.exit(`referenceMarker`),e.exit(`reference`),t):n(r)}}},fs={name:`labelStartImage`,resolveAll:cs.resolveAll,tokenize:function(e,t,n){let r=this,i;return function(t){return e.enter(`labelImage`),e.enter(`labelImageMarker`),e.consume(t),e.exit(`labelImageMarker`),a};function a(t){return t===91?(e.enter(`labelMarker`),e.consume(t),e.exit(`labelMarker`),i=e.exit(`labelImage`),o):n(t)}function o(e){return e===94&&`_hiddenFootnoteSupport`in r.parser.constructs?n(e):(r._labelStarts=r._labelStarts||[],r._labelStarts.push(i),t(e))}}},ps={name:`labelStartLink`,resolveAll:cs.resolveAll,tokenize:function(e,t,n){let r=this,i;return function(t){return e.enter(`labelLink`),e.enter(`labelMarker`),e.consume(t),e.exit(`labelMarker`),i=e.exit(`labelLink`),a};function a(e){return e===94&&`_hiddenFootnoteSupport`in r.parser.constructs?n(e):(r._labelStarts=r._labelStarts||[],r._labelStarts.push(i),t(e))}}},ms={name:`lineEnding`,tokenize:function(e,t){return function(n){return e.enter(`lineEnding`),e.consume(n),e.exit(`lineEnding`),U(e,t,`linePrefix`)}}},hs={name:`thematicBreak`,tokenize:function(e,t,n){let r=0,i;return function(t){return e.enter(`thematicBreak`),i=t,a(t)};function a(a){return a===i?(e.enter(`thematicBreakSequence`),o(a)):r>=3&&(a===null||z(a))?(e.exit(`thematicBreak`),t(a)):n(a)}function o(t){return t===i?(e.consume(t),r++,o):(e.exit(`thematicBreakSequence`),V(t)?U(e,a,`whitespace`)(t):a(t))}}},G={continuation:{tokenize:function(e,t,n){let r=this;return r.containerState._closeFlow=void 0,e.check(ha,function(n){return r.containerState.furtherBlankLines=r.containerState.furtherBlankLines||r.containerState.initialBlankLine,U(e,t,`listItemIndent`,r.containerState.size+1)(n)},function(n){return r.containerState.furtherBlankLines||!V(n)?(r.containerState.furtherBlankLines=void 0,r.containerState.initialBlankLine=void 0,i(n)):(r.containerState.furtherBlankLines=void 0,r.containerState.initialBlankLine=void 0,e.attempt(_s,t,i)(n))});function i(i){return r.containerState._closeFlow=!0,r.interrupt=void 0,U(e,e.attempt(G,t,n),`linePrefix`,r.parser.constructs.disable.null.includes(`codeIndented`)?void 0:4)(i)}}},exit:function(e){e.exit(this.containerState.type)},name:`list`,tokenize:function(e,t,n){let r=this,i=r.events[r.events.length-1],a=i&&i[1].type===`linePrefix`?i[2].sliceSerialize(i[1],!0).length:0,o=0;return function(t){let i=r.containerState.type||(t===42||t===43||t===45?`listUnordered`:`listOrdered`);if(i===`listUnordered`?!r.containerState.marker||t===r.containerState.marker:_i(t)){if(r.containerState.type||(r.containerState.type=i,e.enter(i,{_container:!0})),i===`listUnordered`)return e.enter(`listItemPrefix`),t===42||t===45?e.check(hs,n,c)(t):c(t);if(!r.interrupt||t===49)return e.enter(`listItemPrefix`),e.enter(`listItemValue`),s(t)}return n(t)};function s(t){return _i(t)&&++o<10?(e.consume(t),s):(!r.interrupt||o<2)&&(r.containerState.marker?t===r.containerState.marker:t===41||t===46)?(e.exit(`listItemValue`),c(t)):n(t)}function c(t){return e.enter(`listItemMarker`),e.consume(t),e.exit(`listItemMarker`),r.containerState.marker=r.containerState.marker||t,e.check(ha,r.interrupt?n:l,e.attempt(gs,d,u))}function l(e){return r.containerState.initialBlankLine=!0,a++,d(e)}function u(t){return V(t)?(e.enter(`listItemPrefixWhitespace`),e.consume(t),e.exit(`listItemPrefixWhitespace`),d):n(t)}function d(n){return r.containerState.size=a+r.sliceSerialize(e.exit(`listItemPrefix`),!0).length,t(n)}}},gs={partial:!0,tokenize:function(e,t,n){let r=this;return U(e,function(e){let i=r.events[r.events.length-1];return!V(e)&&i&&i[1].type===`listItemPrefixWhitespace`?t(e):n(e)},`listItemPrefixWhitespace`,r.parser.constructs.disable.null.includes(`codeIndented`)?void 0:5)}},_s={partial:!0,tokenize:function(e,t,n){let r=this;return U(e,function(e){let i=r.events[r.events.length-1];return i&&i[1].type===`listItemIndent`&&i[2].sliceSerialize(i[1],!0).length===r.containerState.size?t(e):n(e)},`listItemIndent`,r.containerState.size+1)}},ec={name:`setextUnderline`,resolveTo:function(e,t){let n=new sa,r=e.length,i,a,o;for(;r--;)if(e[r][0]===`enter`){if(e[r][1].type===`content`){i=r;break}e[r][1].type===`paragraph`&&(a=r)}else e[r][1].type===`content`&&n.add(r,1,[]),!o&&e[r][1].type===`definition`&&(o=r);let s={type:`setextHeading`,start:{...e[i][1].start},end:{...e[e.length-1][1].end}};return e[a][1].type=`setextHeadingText`,o?(n.add(a,0,[[`enter`,s,t]]),n.add(o+1,0,[[`exit`,e[i][1],t]]),e[i][1].end={...e[o][1].end}):e[i][1]=s,n.add(e.length,0,[[`exit`,s,t]]),n.consume(e),e},tokenize:function(e,t,n){let r=this,i;return function(t){let o=r.events.length,s;for(;o--;)if(r.events[o][1].type!==`lineEnding`&&r.events[o][1].type!==`linePrefix`&&r.events[o][1].type!==`content`){s=r.events[o][1].type===`paragraph`;break}return!r.parser.lazy[r.now().line]&&(r.interrupt||s)?(e.enter(`setextHeadingLine`),i=t,function(t){return e.enter(`setextHeadingLineSequence`),a(t)}(t)):n(t)};function a(t){return t===i?(e.consume(t),a):(e.exit(`setextHeadingLineSequence`),V(t)?U(e,o,`lineSuffix`)(t):o(t))}function o(r){return r===null||z(r)?(e.exit(`setextHeadingLine`),t(r)):n(r)}}},tc={tokenize:function(e){let t=this,n=e.attempt(ha,function(r){if(r===null)e.consume(r);else return e.enter(`lineEndingBlank`),e.consume(r),e.exit(`lineEndingBlank`),t.currentConstruct=void 0,n},e.attempt(this.parser.constructs.flowInitial,r,U(e,e.attempt(this.parser.constructs.flow,r,e.attempt(uo,r)),`linePrefix`)));return n;function r(r){if(r===null)e.consume(r);else return e.enter(`lineEnding`),e.consume(r),e.exit(`lineEnding`),t.currentConstruct=void 0,n}}},nc={resolveAll:oc()},rc=ac(`string`),ic=ac(`text`);function ac(e){return{resolveAll:oc(e===`text`?sc:void 0),tokenize:function(t){let n=this,r=this.parser.constructs[e],i=t.attempt(r,a,o);return a;function a(e){return c(e)?i(e):o(e)}function o(e){if(e===null)t.consume(e);else return t.enter(`data`),t.consume(e),s}function s(e){return c(e)?(t.exit(`data`),i(e)):(t.consume(e),s)}function c(e){if(e===null)return!0;let t=r[e],i=-1;if(t)for(;++i<t.length;){let e=t[i];if(!e.previous||e.previous.call(n,n.previous))return!0}return!1}}}}function oc(e){return function(t,n){let r=-1,i;for(;++r<=t.length;)i===void 0?t[r]&&t[r][1].type===`data`&&(i=r,r++):t[r]&&t[r][1].type===`data`||(r!==i+2&&(t[i][1].end=t[r-1][1].end,t.splice(i+2,r-i-2),r=i+2),i=void 0);return e?e(t,n):t}}function sc(e,t){let n=new sa,r=0;for(;++r<=e.length;)if((r===e.length||e[r][1].type===`lineEnding`)&&e[r-1][1].type===`data`){let i=e[r-1][1],a=t.sliceStream(i),o=a.length,s=-1,c=0,l;for(;o--;){let e=a[o];if(typeof e==`string`){for(s=e.length;e.charCodeAt(s-1)===32;)c++,s--;if(s)break;s=-1}else if(e===-2)l=!0,c++;else if(e!==-1){o++;break}}if(t._contentTypeTextTrailing&&r===e.length&&(c=0),c){let a={type:r===e.length||l||c<2?`lineSuffix`:`hardBreakTrailing`,start:{_bufferIndex:o?s:i.start._bufferIndex+s,_index:i.start._index+o,line:i.end.line,column:i.end.column-c,offset:i.end.offset-c},end:{...i.end}};i.end={...a.start},i.start.offset===i.end.offset?Object.assign(i,a):n.add(r,0,[[`enter`,a,t],[`exit`,a,t]])}r++}return n.consume(e),e}var cc=r({attentionMarkers:()=>gc,contentInitial:()=>uc,disable:()=>_c,document:()=>lc,flow:()=>fc,flowInitial:()=>dc,insideSpan:()=>hc,string:()=>pc,text:()=>mc}),lc={42:G,43:G,45:G,48:G,49:G,50:G,51:G,52:G,53:G,54:G,55:G,56:G,57:G,62:ga},uc={91:_o},dc={[-2]:ro,[-1]:ro,32:ro},fc={35:ns,42:hs,45:[ec,hs],60:as,61:ec,95:hs,96:no,126:no},pc={38:eo,92:_a},mc={[-5]:ms,[-4]:ms,[-3]:ms,33:fs,38:eo,42:fa,60:[ma,ss],91:ps,92:[ts,_a],93:cs,95:fa,96:ao},hc={null:[fa,nc]},gc={null:[42,95]},_c={null:[]};function el(e,t,n){let r={_bufferIndex:-1,_index:0,line:n&&n.line||1,column:n&&n.column||1,offset:n&&n.offset||0},i={},a=[],o=[],s=[],c={attempt:g(function(e,t){_(e,t.from)}),check:g(h),consume:function(e){z(e)?(r.line++,r.column=1,r.offset+=e===-3?2:1,v()):e!==-1&&(r.column++,r.offset++),r._bufferIndex<0?r._index++:(r._bufferIndex++,r._bufferIndex===o[r._index].length&&(r._bufferIndex=-1,r._index++)),l.previous=e},enter:function(e,t){let n=t||{};return n.type=e,n.start=f(),l.events.push([`enter`,n,l]),s.push(n),n},exit:function(e){let t=s.pop();return t.end=f(),l.events.push([`exit`,t,l]),t},interrupt:g(h,{interrupt:!0})},l={code:null,containerState:{},defineSkip:function(e){i[e.line]=e.column,v()},events:[],now:f,parser:e,previous:null,sliceSerialize:function(e,t){return nl(d(e),t)},sliceStream:d,write:function(e){return o=F(o,e),p(),o[o.length-1]===null?(_(t,0),l.events=da(a,l.events,l),l.events):[]}},u=t.tokenize.call(l,c);return t.resolveAll&&a.push(t),l;function d(e){return tl(o,e)}function f(){let{_bufferIndex:e,_index:t,line:n,column:i,offset:a}=r;return{_bufferIndex:e,_index:t,line:n,column:i,offset:a}}function p(){for(;r._index<o.length;){let e=o[r._index];if(typeof e==`string`){let t=r._index;for(r._bufferIndex<0&&(r._bufferIndex=0);r._index===t&&r._bufferIndex<e.length;)m(e.charCodeAt(r._bufferIndex))}else m(e)}}function m(e){u=u(e)}function h(e,t){t.restore()}function g(e,t){return function(n,i,a){let o,u,d,p;return Array.isArray(n)?m(n):`tokenize`in n?m([n]):function(e){return function(t){let n=t!==null&&e[t],r=t!==null&&e.null;return m([...Array.isArray(n)?n:n?[n]:[],...Array.isArray(r)?r:r?[r]:[]])(t)}}(n);function m(e){return o=e,u=0,e.length===0?a:h(e[u])}function h(e){return function(n){return p=function(){let e=f(),t=l.previous,n=l.currentConstruct,i=l.events.length,a=Array.from(s);return{from:i,restore:function(){r=e,l.previous=t,l.currentConstruct=n,l.events.length=i,s=a,v()}}}(),d=e,e.partial||(l.currentConstruct=e),e.name&&l.parser.constructs.disable.null.includes(e.name)?_(n):e.tokenize.call(t?Object.assign(Object.create(l),t):l,c,g,_)(n)}}function g(t){return e(d,p),i}function _(e){return p.restore(),++u<o.length?h(o[u]):a}}}function _(e,t){e.resolveAll&&!a.includes(e)&&a.push(e),e.resolve&&P(l.events,t,l.events.length-t,e.resolve(l.events.slice(t),l)),e.resolveTo&&(l.events=e.resolveTo(l.events,l))}function v(){r.line in i&&r.column<2&&(r.column=i[r.line],r.offset+=i[r.line]-1)}}function tl(e,t){let n=t.start._index,r=t.start._bufferIndex,i=t.end._index,a=t.end._bufferIndex,o;if(n===i)o=[e[n].slice(r,a)];else{if(o=e.slice(n,i),r>-1){let e=o[0];typeof e==`string`?o[0]=e.slice(r):o.shift()}a>0&&o.push(e[i].slice(0,a))}return o}function nl(e,t){let n=-1,r=[],i;for(;++n<e.length;){let a=e[n],o;if(typeof a==`string`)o=a;else switch(a){case-5:o=`\r`;break;case-4:o=`
`;break;case-3:o=`\r
`;break;case-2:o=t?` `:`	`;break;case-1:if(!t&&i)continue;o=` `;break;default:o=String.fromCharCode(a)}i=a===-2,r.push(o)}return r.join(``)}function rl(e){let t={constructs:di([cc,...(e||{}).extensions||[]]),content:n(oa),defined:[],document:n(la),flow:n(tc),lazy:{},string:n(rc),text:n(ic)};return t;function n(e){return function(n){return el(t,e,n)}}}var il=/[\0\t\n\r]/g;function al(){let e=1,t=``,n=!0,r;return function(i,a,o){i=t+(typeof i==`string`?i.toString():new TextDecoder(a||void 0).decode(i));let s=[],c=0;for(t=``,n&&=(i.charCodeAt(0)===65279&&c++,void 0);c<i.length;){il.lastIndex=c;let n=il.exec(i),a=n&&n.index!==void 0?n.index:i.length,o=i.charCodeAt(a);if(!n){t=i.slice(c);break}if(o===10&&c===a&&r)s.push(-3),r=void 0;else switch(r&&=(s.push(-5),void 0),c<a&&(s.push(i.slice(c,a)),e+=a-c),o){case 0:s.push(65533),e++;break;case 9:{let t=Math.ceil(e/4)*4;for(s.push(-2);e++<t;)s.push(-1);break}case 10:s.push(-4),e=1;break;default:r=!0,e=1}c=a+1}return o&&(r&&s.push(-5),t&&s.push(t),s.push(null)),s}}var ol=/\\([!-/:-@[-`{-~])|&(#(?:\d{1,7}|x[\da-f]{1,6})|[\da-z]{1,31});/gi;function sl(e,t,n){if(t)return t;if(n.charCodeAt(0)===35){let e=n.charCodeAt(1),t=e===120||e===88;return mi(n.slice(t?2:1),t?16:10)}return li(n)||e}var cl={}.hasOwnProperty;function ll(e,t,n){return t&&typeof t==`object`&&(n=t,t=void 0),ul(n)(function(e){for(;!co(e););return e}(rl(n).document().write(al()(e,t,!0))))}function ul(e){let t={afterExit:[],beforeEnter:[],transforms:[],canContainEols:[`emphasis`,`fragment`,`heading`,`paragraph`,`strong`],enter:{autolink:a(y),autolinkProtocol:d,autolinkEmail:d,atxHeading:a(g),blockQuote:a(function(){return{type:`blockquote`,children:[],position:void 0}}),characterEscape:d,characterReference:d,codeFenced:a(h),codeFencedFenceInfo:o,codeFencedFenceMeta:o,codeIndented:a(h,o),codeText:a(function(){return{type:`inlineCode`,value:``,position:void 0}},o),codeTextData:d,data:d,codeFlowValue:d,definition:a(function(){return{type:`definition`,identifier:``,label:null,title:null,url:``,position:void 0}}),definitionDestinationString:o,definitionLabelString:o,definitionTitleString:o,emphasis:a(function(){return{type:`emphasis`,children:[],position:void 0}}),hardBreakEscape:a(_),hardBreakTrailing:a(_),htmlFlow:a(v,o),htmlFlowData:d,htmlText:a(v,o),htmlTextData:d,image:a(function(){return{type:`image`,title:null,url:``,alt:null,position:void 0}}),label:o,link:a(y),listItem:a(function(e){return{type:`listItem`,spread:e._spread,checked:null,children:[],position:void 0}}),listItemValue:function(e){if(this.data.expectingFirstListItemValue){let t=this.stack[this.stack.length-2];t.start=Number.parseInt(this.sliceSerialize(e),10),this.data.expectingFirstListItemValue=void 0}},listOrdered:a(b,function(){this.data.expectingFirstListItemValue=!0}),listUnordered:a(b),paragraph:a(function(){return{type:`paragraph`,children:[],position:void 0}}),reference:function(){this.data.referenceType=`collapsed`},referenceString:o,resourceDestinationString:o,resourceTitleString:o,setextHeading:a(g),strong:a(function(){return{type:`strong`,children:[],position:void 0}}),thematicBreak:a(function(){return{type:`thematicBreak`,position:void 0}})},exit:{atxHeading:c(),atxHeadingSequence:function(e){let t=this.stack[this.stack.length-1];t.depth||=this.sliceSerialize(e).length},autolink:c(),autolinkEmail:function(e){f.call(this,e);let t=this.stack[this.stack.length-1];t.url=`mailto:`+this.sliceSerialize(e)},autolinkProtocol:function(e){f.call(this,e);let t=this.stack[this.stack.length-1];t.url=this.sliceSerialize(e)},blockQuote:c(),characterEscapeValue:f,characterReferenceMarkerHexadecimal:m,characterReferenceMarkerNumeric:m,characterReferenceValue:function(e){let t=this.sliceSerialize(e),n=this.data.characterReferenceType,r;n?(r=mi(t,n===`characterReferenceMarkerNumeric`?10:16),this.data.characterReferenceType=void 0):r=li(t);let i=this.stack[this.stack.length-1];i.value+=r},characterReference:function(e){let t=this.stack.pop();t.position.end=K(e.end)},codeFenced:c(function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.value=e.replace(/^(\r?\n|\r)|(\r?\n|\r)$/g,``),this.data.flowCodeInside=void 0}),codeFencedFence:function(){this.data.flowCodeInside||(this.buffer(),this.data.flowCodeInside=!0)},codeFencedFenceInfo:function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.lang=e},codeFencedFenceMeta:function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.meta=e},codeFlowValue:f,codeIndented:c(function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.value=e.replace(/(\r?\n|\r)$/g,``)}),codeText:c(function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.value=e}),codeTextData:f,data:f,definition:c(),definitionDestinationString:function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.url=e},definitionLabelString:function(e){let t=this.resume(),n=this.stack[this.stack.length-1];n.label=t,n.identifier=I(this.sliceSerialize(e)).toLowerCase()},definitionTitleString:function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.title=e},emphasis:c(),hardBreakEscape:c(p),hardBreakTrailing:c(p),htmlFlow:c(function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.value=e}),htmlFlowData:f,htmlText:c(function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.value=e}),htmlTextData:f,image:c(function(){let e=this.stack[this.stack.length-1];if(this.data.inReference){let t=this.data.referenceType||`shortcut`;e.type+=`Reference`,e.referenceType=t,delete e.url,delete e.title}else delete e.identifier,delete e.label;this.data.referenceType=void 0}),label:function(){let e=this.stack[this.stack.length-1],t=this.resume(),n=this.stack[this.stack.length-1];this.data.inReference=!0,n.type===`link`?n.children=e.children:n.alt=t},labelText:function(e){let t=this.sliceSerialize(e),n=this.stack[this.stack.length-2];n.label=t.replace(ol,sl),n.identifier=I(t).toLowerCase()},lineEnding:function(e){let n=this.stack[this.stack.length-1];if(this.data.atHardBreak){let t=n.children[n.children.length-1];t.position.end=K(e.end),this.data.atHardBreak=void 0}else!this.data.setextHeadingSlurpLineEnding&&t.canContainEols.includes(n.type)&&(d.call(this,e),f.call(this,e))},link:c(function(){let e=this.stack[this.stack.length-1];if(this.data.inReference){let t=this.data.referenceType||`shortcut`;e.type+=`Reference`,e.referenceType=t,delete e.url,delete e.title}else delete e.identifier,delete e.label;this.data.referenceType=void 0}),listItem:c(),listOrdered:c(),listUnordered:c(),paragraph:c(),referenceString:function(e){let t=this.resume(),n=this.stack[this.stack.length-1];n.label=t,n.identifier=I(this.sliceSerialize(e)).toLowerCase(),this.data.referenceType=`full`},resourceDestinationString:function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.url=e},resourceTitleString:function(){let e=this.resume(),t=this.stack[this.stack.length-1];t.title=e},resource:function(){this.data.inReference=void 0},setextHeading:c(function(){this.data.setextHeadingSlurpLineEnding=void 0}),setextHeadingLineSequence:function(e){let t=this.stack[this.stack.length-1];t.depth=this.sliceSerialize(e).codePointAt(0)===61?1:2},setextHeadingText:function(){this.data.setextHeadingSlurpLineEnding=!0},strong:c(),thematicBreak:c()}};dl(t,(e||{}).mdastExtensions||[]);let n={};return function(e){let a={type:`root`,children:[],position:void 0},c={stack:[a],tokenStack:[],config:t,enter:s,exit:l,buffer:o,resume:u,data:n},d=[],f=[],p=-1;for(;++p<e.length;)f.push(e[p]),(e[p][1].type===`listOrdered`||e[p][1].type===`listUnordered`)&&(e[p][0]===`enter`?d.push(f.length-1):i(f,d.pop()));for(e=f,p=-1;++p<e.length;){let n=t[e[p][0]];e[p][0]===`enter`&&t.beforeEnter.length>0&&r(t.beforeEnter,{...c,sliceSerialize:e[p][2].sliceSerialize},e[p][1]),cl.call(n,e[p][1].type)&&n[e[p][1].type].call({...c,sliceSerialize:e[p][2].sliceSerialize},e[p][1]),e[p][0]===`exit`&&t.afterExit.length>0&&r(t.afterExit,{...c,sliceSerialize:e[p][2].sliceSerialize},e[p][1])}if(c.tokenStack.length>0){let e=c.tokenStack[c.tokenStack.length-1];(e[1]||pl).call(c,void 0,e[0])}for(a.position={start:K(e.length>0?e[0][1].start:{line:1,column:1,offset:0}),end:K(e.length>0?e[e.length-2][1].end:{line:1,column:1,offset:0})},p=-1;++p<t.transforms.length;)a=t.transforms[p](a)||a;return a};function r(e,t,n){let r=-1;for(;++r<e.length;)e[r].call(t,n)}function i(e,t){let n=e.length-1,r=t-1,i=-1,a=!1,o,s,c,l,u=[];for(;++r<=n;){let t=e[r];switch(t[1].type){case`listUnordered`:case`listOrdered`:case`blockQuote`:t[0]===`enter`?i++:i--,l=void 0;break;case`lineEndingBlank`:t[0]===`enter`&&(o&&!l&&!i&&!c&&(c=r),l=void 0);break;case`linePrefix`:case`listItemValue`:case`listItemMarker`:case`listItemPrefix`:case`listItemPrefixWhitespace`:break;default:l=void 0}if(!i&&t[0]===`enter`&&t[1].type===`listItemPrefix`||i===-1&&t[0]===`exit`&&(t[1].type===`listUnordered`||t[1].type===`listOrdered`)){if(o){let n=r;for(s=void 0;n--;){let t=e[n];if(t[1].type===`lineEnding`||t[1].type===`lineEndingBlank`){if(t[0]===`exit`)continue;s&&(e[s][1].type=`lineEndingBlank`,a=!0),t[1].type=`lineEnding`,s=n}else if(t[1].type!==`linePrefix`&&t[1].type!==`blockQuotePrefix`&&t[1].type!==`blockQuotePrefixWhitespace`&&t[1].type!==`blockQuoteMarker`&&t[1].type!==`listItemIndent`)break}c&&(!s||c<s)&&(o._spread=!0),o.end=Object.assign({},s?e[s][1].start:t[1].end),u.push({at:s||r,event:[`exit`,o,t[2]]})}if(t[1].type===`listItemPrefix`){let e={type:`listItem`,_spread:!1,start:Object.assign({},t[1].start),end:void 0};o=e,u.push({at:r,event:[`enter`,e,t[2]]}),c=void 0,l=!0}}}let d=e.splice(t),f=0;for(r=-1;++r<d.length;){for(;f<u.length&&u[f].at===t+r;)e.push(u[f++].event);e.push(d[r])}e[t][1]._spread=a}function a(e,t){return function(n){s.call(this,e(n),n),t&&t.call(this,n)}}function o(){this.stack.push({type:`fragment`,children:[]})}function s(e,t,n){this.stack[this.stack.length-1].children.push(e),this.stack.push(e),this.tokenStack.push([t,n||void 0]),e.position={start:K(t.start),end:void 0}}function c(e){return function(t){e&&e.call(this,t),l.call(this,t)}}function l(e,t){let n=this.stack.pop(),r=this.tokenStack.pop();if(!r)throw Error("Cannot close `"+e.type+"` ("+ln({start:e.start,end:e.end})+`): it’s not open`);r[0].type!==e.type&&(t?t.call(this,e,r[0]):(r[1]||pl).call(this,e,r[0])),n.position.end=K(e.end)}function u(){return ai(this.stack.pop())}function d(e){let t=this.stack[this.stack.length-1].children,n=t[t.length-1];n&&n.type===`text`||(n={type:`text`,value:``,position:void 0},n.position={start:K(e.start),end:void 0},t.push(n)),this.stack.push(n)}function f(e){let t=this.stack.pop();t.value+=this.sliceSerialize(e),t.position.end=K(e.end)}function p(){this.data.atHardBreak=!0}function m(e){this.data.characterReferenceType=e.type}function h(){return{type:`code`,lang:null,meta:null,value:``,position:void 0}}function g(){return{type:`heading`,depth:0,children:[],position:void 0}}function _(){return{type:`break`,position:void 0}}function v(){return{type:`html`,value:``,position:void 0}}function y(){return{type:`link`,title:null,url:``,children:[],position:void 0}}function b(e){return{type:`list`,ordered:e.type===`listOrdered`,start:null,spread:e._spread,children:[],position:void 0}}}function K(e){return{line:e.line,column:e.column,offset:e.offset}}function dl(e,t){let n=-1;for(;++n<t.length;){let r=t[n];Array.isArray(r)?dl(e,r):fl(e,r)}}function fl(e,t){let n;for(n in t)if(cl.call(t,n))switch(n){case`canContainEols`:case`transforms`:{let r=t[n];r&&e[n].push(...r);break}case`afterExit`:case`beforeEnter`:{let r=t[n];r&&e[n].push(r);break}case`enter`:case`exit`:{let r=t[n];r&&Object.assign(e[n],r)}}}function pl(e,t){throw Error(e?"Cannot close `"+e.type+"` ("+ln({start:e.start,end:e.end})+"): a different token (`"+t.type+"`, "+ln({start:t.start,end:t.end})+`) is open`:"Cannot close document, a token (`"+t.type+"`, "+ln({start:t.start,end:t.end})+`) is still open`)}function ml(e){let t=this;t.parser=function(n){return ll(n,{...t.data(`settings`),...e,extensions:t.data(`micromarkExtensions`)||[],mdastExtensions:t.data(`fromMarkdownExtensions`)||[]})}}function hl(e,t){let n=t.referenceType,r=`]`;if(n===`collapsed`?r+=`[]`:n===`full`&&(r+=`[`+(t.label||t.identifier)+`]`),t.type===`imageReference`)return[{type:`text`,value:`![`+t.alt+r}];let i=e.all(t),a=i[0];a&&a.type===`text`?a.value=`[`+a.value:i.unshift({type:`text`,value:`[`});let o=i[i.length-1];return o&&o.type===`text`?o.value+=r:i.push({type:`text`,value:r}),i}function gl(e){let t=!1;if(e.type===`list`){t=e.spread||!1;let{children:n}=e,r=-1;for(;!t&&++r<n.length;)t=_l(n[r])}return t}function _l(e){let{spread:t}=e;return t??e.children.length>1}var eu=9,tu=32;function nu(e){let t=String(e),n=/\r?\n|\r/g,r=n.exec(t),i=0,a=[];for(;r;)a.push(ru(t.slice(i,r.index),i>0,!0),r[0]),i=r.index+r[0].length,r=n.exec(t);return a.push(ru(t.slice(i),i>0,!1)),a.join(``)}function ru(e,t,n){let r=0,i=e.length;if(t){let t=e.codePointAt(r);for(;t===eu||t===tu;)r++,t=e.codePointAt(r)}if(n){let t=e.codePointAt(i-1);for(;t===eu||t===tu;)i--,t=e.codePointAt(i-1)}return i>r?e.slice(r,i):``}var iu={blockquote:function(e,t){let n={type:`element`,tagName:`blockquote`,properties:{},children:e.wrap(e.all(t),!0)};return e.patch(t,n),e.applyData(t,n)},break:function(e,t){let n={type:`element`,tagName:`br`,properties:{},children:[]};return e.patch(t,n),[e.applyData(t,n),{type:`text`,value:`
`}]},code:function(e,t){let n=t.value?t.value+`
`:``,r={},i=t.lang?t.lang.split(/\s+/):[];i.length>0&&(r.className=[`language-`+i[0]]);let a={type:`element`,tagName:`code`,properties:r,children:[{type:`text`,value:n}]};return t.meta&&(a.data={meta:t.meta}),e.patch(t,a),a=e.applyData(t,a),a={type:`element`,tagName:`pre`,properties:{},children:[a]},e.patch(t,a),a},delete:function(e,t){let n={type:`element`,tagName:`del`,properties:{},children:e.all(t)};return e.patch(t,n),e.applyData(t,n)},emphasis:function(e,t){let n={type:`element`,tagName:`em`,properties:{},children:e.all(t)};return e.patch(t,n),e.applyData(t,n)},footnoteReference:function(e,t){let n=typeof e.options.clobberPrefix==`string`?e.options.clobberPrefix:`user-content-`,r=String(t.identifier).toUpperCase(),i=ia(r.toLowerCase()),a=e.footnoteOrder.indexOf(r),o,s=e.footnoteCounts.get(r);s===void 0?(s=0,e.footnoteOrder.push(r),o=e.footnoteOrder.length):o=a+1,s+=1,e.footnoteCounts.set(r,s);let c={type:`element`,tagName:`a`,properties:{href:`#`+n+`fn-`+i,id:n+`fnref-`+i+(s>1?`-`+s:``),dataFootnoteRef:!0,ariaDescribedBy:[`footnote-label`]},children:[{type:`text`,value:String(o)}]};e.patch(t,c);let l={type:`element`,tagName:`sup`,properties:{},children:[c]};return e.patch(t,l),e.applyData(t,l)},heading:function(e,t){let n={type:`element`,tagName:`h`+t.depth,properties:{},children:e.all(t)};return e.patch(t,n),e.applyData(t,n)},html:function(e,t){if(e.options.allowDangerousHtml){let n={type:`raw`,value:t.value};return e.patch(t,n),e.applyData(t,n)}},imageReference:function(e,t){let n=String(t.identifier).toUpperCase(),r=e.definitionById.get(n);if(!r)return hl(e,t);let i={src:ia(r.url||``)};t.alt!==null&&t.alt!==void 0&&(i.alt=t.alt),r.title!==null&&r.title!==void 0&&(i.title=r.title);let a={type:`element`,tagName:`img`,properties:i,children:[]};return e.patch(t,a),e.applyData(t,a)},image:function(e,t){let n={src:ia(t.url)};t.alt!==null&&t.alt!==void 0&&(n.alt=t.alt),t.title!==null&&t.title!==void 0&&(n.title=t.title);let r={type:`element`,tagName:`img`,properties:n,children:[]};return e.patch(t,r),e.applyData(t,r)},inlineCode:function(e,t){let n={type:`text`,value:t.value.replace(/\r?\n|\r/g,` `)};e.patch(t,n);let r={type:`element`,tagName:`code`,properties:{},children:[n]};return e.patch(t,r),e.applyData(t,r)},linkReference:function(e,t){let n=String(t.identifier).toUpperCase(),r=e.definitionById.get(n);if(!r)return hl(e,t);let i={href:ia(r.url||``)};r.title!==null&&r.title!==void 0&&(i.title=r.title);let a={type:`element`,tagName:`a`,properties:i,children:e.all(t)};return e.patch(t,a),e.applyData(t,a)},link:function(e,t){let n={href:ia(t.url)};t.title!==null&&t.title!==void 0&&(n.title=t.title);let r={type:`element`,tagName:`a`,properties:n,children:e.all(t)};return e.patch(t,r),e.applyData(t,r)},listItem:function(e,t,n){let r=e.all(t),i=n?gl(n):_l(t),a={},o=[];if(typeof t.checked==`boolean`){let e=r[0],n;e&&e.type===`element`&&e.tagName===`p`?n=e:(n={type:`element`,tagName:`p`,properties:{},children:[]},r.unshift(n)),n.children.length>0&&n.children.unshift({type:`text`,value:` `}),n.children.unshift({type:`element`,tagName:`input`,properties:{type:`checkbox`,checked:t.checked,disabled:!0},children:[]}),a.className=[`task-list-item`]}let s=-1;for(;++s<r.length;){let e=r[s];(i||s!==0||e.type!==`element`||e.tagName!==`p`)&&o.push({type:`text`,value:`
`}),e.type===`element`&&e.tagName===`p`&&!i?o.push(...e.children):o.push(e)}let c=r[r.length-1];c&&(i||c.type!==`element`||c.tagName!==`p`)&&o.push({type:`text`,value:`
`});let l={type:`element`,tagName:`li`,properties:a,children:o};return e.patch(t,l),e.applyData(t,l)},list:function(e,t){let n={},r=e.all(t),i=-1;for(typeof t.start==`number`&&t.start!==1&&(n.start=t.start);++i<r.length;){let e=r[i];if(e.type===`element`&&e.tagName===`li`&&e.properties&&Array.isArray(e.properties.className)&&e.properties.className.includes(`task-list-item`)){n.className=[`contains-task-list`];break}}let a={type:`element`,tagName:t.ordered?`ol`:`ul`,properties:n,children:e.wrap(r,!0)};return e.patch(t,a),e.applyData(t,a)},paragraph:function(e,t){let n={type:`element`,tagName:`p`,properties:{},children:e.all(t)};return e.patch(t,n),e.applyData(t,n)},root:function(e,t){let n={type:`root`,children:e.wrap(e.all(t))};return e.patch(t,n),e.applyData(t,n)},strong:function(e,t){let n={type:`element`,tagName:`strong`,properties:{},children:e.all(t)};return e.patch(t,n),e.applyData(t,n)},table:function(e,t){let n=e.all(t),r=n.shift(),i=[];if(r){let n={type:`element`,tagName:`thead`,properties:{},children:e.wrap([r],!0)};e.patch(t.children[0],n),i.push(n)}if(n.length>0){let r={type:`element`,tagName:`tbody`,properties:{},children:e.wrap(n,!0)},a=sn(t.children[1]),o=on(t.children[t.children.length-1]);a&&o&&(r.position={start:a,end:o}),i.push(r)}let a={type:`element`,tagName:`table`,properties:{},children:e.wrap(i,!0)};return e.patch(t,a),e.applyData(t,a)},tableCell:function(e,t){let n={type:`element`,tagName:`td`,properties:{},children:e.all(t)};return e.patch(t,n),e.applyData(t,n)},tableRow:function(e,t,n){let r=n?n.children:void 0,i=(r?r.indexOf(t):1)===0?`th`:`td`,a=n&&n.type===`table`?n.align:void 0,o=a?a.length:t.children.length,s=-1,c=[];for(;++s<o;){let n=t.children[s],r={},o=a?a[s]:void 0;o&&(r.align=o);let l={type:`element`,tagName:i,properties:r,children:[]};n&&(l.children=e.all(n),e.patch(n,l),l=e.applyData(n,l)),c.push(l)}let l={type:`element`,tagName:`tr`,properties:{},children:e.wrap(c,!0)};return e.patch(t,l),e.applyData(t,l)},text:function(e,t){let n={type:`text`,value:nu(String(t.value))};return e.patch(t,n),e.applyData(t,n)},thematicBreak:function(e,t){let n={type:`element`,tagName:`hr`,properties:{},children:[]};return e.patch(t,n),e.applyData(t,n)},toml:au,yaml:au,definition:au,footnoteDefinition:au};function au(){}var{defineProperty:ou}=Object,su=typeof self==`object`?self:globalThis,cu=(e,t)=>{switch(e){case`Function`:case`SharedWorker`:case`Worker`:case`eval`:case`setInterval`:case`setTimeout`:throw TypeError(`unable to deserialize `+e)}return new su[e](t)},lu=(e,t)=>{let n=(t,n)=>(e.set(n,t),t),r=i=>{if(e.has(i))return e.get(i);let[a,o]=t[i];switch(a){case 0:case-1:return n(o,i);case 1:{let e=n([],i);for(let t of o)e.push(r(t));return e}case 2:{let e=n({},i);for(let[t,n]of o){let i=r(t),a=r(n);i===`__proto__`?ou(e,i,{value:a,configurable:!0,enumerable:!0,writable:!0}):e[i]=a}return e}case 3:return n(new Date(o),i);case 4:{let{source:e,flags:t}=o;return n(new RegExp(e,t),i)}case 5:{let e=n(new Map,i);for(let[t,n]of o)e.set(r(t),r(n));return e}case 6:{let e=n(new Set,i);for(let t of o)e.add(r(t));return e}case 7:{let{name:e,message:t}=o;return n(typeof su[e]==`function`?cu(e,t):Error(t),i)}case 8:return n(BigInt(o),i);case`BigInt`:return n(Object(BigInt(o)),i);case`ArrayBuffer`:return n(new Uint8Array(o).buffer,o);case`DataView`:{let{buffer:e}=new Uint8Array(o);return n(new DataView(e),o)}case`-0`:return-0}return n(cu(a,o),i)};return r},uu=e=>lu(new Map,e)(0),du=``,{toString:fu}={},{keys:pu,is:mu}=Object,hu=e=>{let t=typeof e;if(t!==`object`||!e)return[0,t];let n=fu.call(e).slice(8,-1);switch(n){case`Array`:return[1,du];case`Object`:return[2,du];case`Date`:return[3,du];case`RegExp`:return[4,du];case`Map`:return[5,du];case`Set`:return[6,du];case`DataView`:return[1,n]}return n.includes(`Array`)?[1,n]:e instanceof Error?[7,e.name||`Error`]:[2,n]},gu=([e,t])=>e===0&&(t===`function`||t===`symbol`),_u=(e,t,n,r)=>{let i=(e,t)=>{let i=r.push(e)-1;return n.set(t,i),i},a=o=>{if(n.has(o))return n.get(o);let[s,c]=hu(o);switch(s){case 0:{let t=o;switch(c){case`bigint`:s=8,t=o.toString();break;case`number`:if(!o&&mu(o,-0))return r.push([`-0`])-1;break;case`function`:case`symbol`:if(e)throw TypeError(`unable to serialize `+c);t=null;break;case`undefined`:return i([-1],o)}return i([s,t],o)}case 1:{if(c){let e=o;return c===`DataView`?e=new Uint8Array(o.buffer):c===`ArrayBuffer`&&(e=new Uint8Array(o)),i([c,[...e]],o)}let e=[],t=i([s,e],o);for(let t of o)e.push(a(t));return t}case 2:{if(c)switch(c){case`BigInt`:return i([c,o.toString()],o);case`Boolean`:case`Number`:case`String`:return i([c,o.valueOf()],o)}if(t&&`toJSON`in o)return a(o.toJSON());let n=[],r=i([s,n],o);for(let t of pu(o))(e||!gu(hu(o[t])))&&n.push([a(t),a(o[t])]);return r}case 3:return i([s,isNaN(o.getTime())?du:o.toISOString()],o);case 4:{let{source:e,flags:t}=o;return i([s,{source:e,flags:t}],o)}case 5:{let t=[],n=i([s,t],o);for(let[n,r]of o)(e||!(gu(hu(n))||gu(hu(r))))&&t.push([a(n),a(r)]);return n}case 6:{let t=[],n=i([s,t],o);for(let n of o)(e||!gu(hu(n)))&&t.push(a(n));return n}}let{message:l}=o;return i([s,{name:c,message:l}],o)};return a},ed=(e,{json:t,lossy:n}={})=>{let r=[];return _u(!(t||n),!!t,new Map,r)(e),r},td=typeof structuredClone==`function`?(e,t)=>t&&(`json`in t||`lossy`in t)?uu(ed(e,t)):structuredClone(e):(e,t)=>uu(ed(e,t));function nd(e,t){let n=[{type:`text`,value:`↩`}];return t>1&&n.push({type:`element`,tagName:`sup`,properties:{},children:[{type:`text`,value:String(t)}]}),n}function rd(e,t){return`Back to reference `+(e+1)+(t>1?`-`+t:``)}function id(e){let t=typeof e.options.clobberPrefix==`string`?e.options.clobberPrefix:`user-content-`,n=e.options.footnoteBackContent||nd,r=e.options.footnoteBackLabel||rd,i=e.options.footnoteLabel||`Footnotes`,a=e.options.footnoteLabelTagName||`h2`,o=e.options.footnoteLabelProperties||{className:[`sr-only`]},s=[],c=[],l=-1;for(;++l<e.footnoteOrder.length;){let t=e.footnoteById.get(e.footnoteOrder[l]);t&&(s[l]=e.all(t))}for(l=-1;++l<e.footnoteOrder.length;){let i=e.footnoteById.get(e.footnoteOrder[l]);if(!i)continue;let a=s[l],o=String(i.identifier).toUpperCase(),u=ia(o.toLowerCase()),d=0,f=[],p=e.footnoteCounts.get(o);for(;p!==void 0&&++d<=p;){f.length>0&&f.push({type:`text`,value:` `});let e=typeof n==`string`?n:n(l,d);typeof e==`string`&&(e={type:`text`,value:e}),f.push({type:`element`,tagName:`a`,properties:{href:`#`+t+`fnref-`+u+(d>1?`-`+d:``),dataFootnoteBackref:``,ariaLabel:typeof r==`string`?r:r(l,d),className:[`data-footnote-backref`]},children:Array.isArray(e)?e:[e]})}let m=a[a.length-1];if(m&&m.type===`element`&&m.tagName===`p`){let e=m.children[m.children.length-1];e&&e.type===`text`?e.value+=` `:m.children.push({type:`text`,value:` `}),m.children.push(...f)}else a.push(...f);let h={type:`element`,tagName:`li`,properties:{id:t+`fn-`+u},children:e.wrap(a,!0)};e.patch(i,h),c.push(h)}if(c.length!==0)return{type:`element`,tagName:`section`,properties:{dataFootnotes:!0,className:[`footnotes`]},children:[{type:`element`,tagName:a,properties:{...td(o),id:`footnote-label`},children:[{type:`text`,value:i}]},{type:`text`,value:`
`},{type:`element`,tagName:`ol`,properties:{},children:e.wrap(c,!0)},{type:`text`,value:`
`}]}}var ad=(function(e){if(e==null)return ld;if(typeof e==`function`)return cd(e);if(typeof e==`object`)return Array.isArray(e)?od(e):sd(e);if(typeof e==`string`)return function(e){return cd(function(t){return t&&t.type===e})}(e);throw Error(`Expected function, string, or object as test`)});function od(e){let t=[],n=-1;for(;++n<e.length;)t[n]=ad(e[n]);return cd(function(...e){let n=-1;for(;++n<t.length;)if(t[n].apply(this,e))return!0;return!1})}function sd(e){let t=e;return cd(function(n){let r=n,i;for(i in e)if(r[i]!==t[i])return!1;return!0})}function cd(e){return function(t,n,r){return!!(typeof t==`object`&&t&&`type`in t&&e.call(this,t,typeof n==`number`?n:void 0,r||void 0))}}function ld(){return!0}var ud=[],dd=`skip`;function fd(e,t,n,r){if(!e||typeof e!=`object`)throw Error("Unexpected value `"+e+"` for `tree`, expected node");let i=!0,a,o,s,c;if(typeof n==`function`||n&&typeof n==`object`?(a=t,o=n,r&&(i=!1)):(o=t,n&&(i=!1)),typeof o==`function`)s=o;else if(o&&typeof o==`object`){if(o.enter!==null&&o.enter!==void 0){if(typeof o.enter==`function`)s=o.enter;else throw Error("Unexpected value `"+o.enter+"` for `visitors.enter`, expected optional visitor")}if(typeof o.exit==`function`)c=o.exit;else throw Error("Unexpected value `"+o.exit+"` for `visitors.exit`, expected visitor (pass a visitor directly if you only want an enter visitor)")}else throw Error("Unexpected value `"+o+"` for `enter` or `visitors`, expected visitor or object with visitors");let l=ad(a),u=i?1:-1;d(e,void 0,[])();function d(e,t,n){let r=e&&typeof e==`object`?e:{};if(typeof r.type==`string`){let t=typeof r.tagName==`string`?r.tagName:typeof r.name==`string`?r.name:void 0;Object.defineProperty(o,"name",{value:`node (`+(e.type+(t?`<`+t+`>`:``))+`)`})}return o;function o(){let r=!a||l(e,t,n[n.length-1]||void 0),o=ud;if(s&&r&&(o=pd(s(e,n,t)))[0]===!1)return o;if(`children`in e&&e.children){let t=e;if(t.children&&o[0]!==`skip`){let e=(i?-1:t.children.length)+u,r=[...n,t];for(;e>-1&&e<t.children.length;){let n=d(t.children[e],e,r)();if(n[0]===!1)return n;e=typeof n[1]==`number`?n[1]:e+u}}}if(c&&r){let r=pd(c(e,n,t));if(r[0]===`skip`)throw Error("Unexpected value `"+r[0]+"` from `exit`, expected `CONTINUE`, `EXIT`, index, or nothing");if(r[0]===!1||typeof r[1]==`number`)return r}return o}}}function pd(e){return Array.isArray(e)?e:typeof e==`number`?[!0,e]:e==null?ud:[e]}function md(e,t,n,r){let i,a,o;typeof n==`function`||n&&typeof n==`object`?(i=t,a=n,o=r):(a=t,o=n),typeof a==`function`?fd(e,i,gd(a),o):fd(e,i,hd(a),o)}function hd(e){return!e||typeof e!=`object`?e:{enter:typeof e.enter==`function`?gd(e.enter):e.enter,exit:typeof e.exit==`function`?gd(e.exit):e.exit}}function gd(e){return function(t,n,r){return e(t,r,n[n.length-1])}}var _d={}.hasOwnProperty,ef={};function tf(e,t){let n=t||ef,r=new Map,i=new Map,a={all:function(e){let t=[];if(`children`in e){let n=e.children,r=-1;for(;++r<n.length;){let i=a.one(n[r],e);if(i){if(r&&n[r-1].type===`break`&&(!Array.isArray(i)&&i.type===`text`&&(i.value=sf(i.value)),!Array.isArray(i)&&i.type===`element`)){let e=i.children[0];e&&e.type===`text`&&(e.value=sf(e.value))}Array.isArray(i)?t.push(...i):t.push(i)}}}return t},applyData:rf,definitionById:r,footnoteById:i,footnoteCounts:new Map,footnoteOrder:[],handlers:{...iu,...n.handlers},one:function(e,t){let{type:n}=e,r=a.handlers[n];if(_d.call(a.handlers,n)&&r)return r(a,e,t);if(a.options.passThrough&&a.options.passThrough.includes(n)){if(`children`in e){let{children:t,...n}=e;return{...td(n),children:a.all(e)}}return td(e)}return(a.options.unknownHandler||af)(a,e,t)},options:n,patch:nf,wrap:of};return md(e,function(e){if(e.type===`definition`||e.type===`footnoteDefinition`){let t=String(e.identifier).toUpperCase();e.type===`definition`?r.has(t)||r.set(t,e):i.has(t)||i.set(t,e)}}),a}function nf(e,t){e.position&&(t.position=function(e){let t=sn(e),n=on(e);if(t&&n)return{start:t,end:n}}(e))}function rf(e,t){let n=t;if(e&&e.data){let{hChildren:t,hName:r,hProperties:i}=e.data;typeof r==`string`&&(n.type===`element`?n.tagName=r:n={type:`element`,tagName:r,properties:{},children:`children`in n?n.children:[n]}),n.type===`element`&&i&&Object.assign(n.properties,td(i)),`children`in n&&n.children&&t!=null&&(n.children=t)}return n}function af(e,t){let n=t.data||{},r=`value`in t&&!(_d.call(n,`hProperties`)||_d.call(n,`hChildren`))?{type:`text`,value:t.value}:{type:`element`,tagName:`div`,properties:{},children:e.all(t)};return e.patch(t,r),e.applyData(t,r)}function of(e,t){let n=[],r=-1;for(t&&n.push({type:`text`,value:`
`});++r<e.length;)r&&n.push({type:`text`,value:`
`}),n.push(e[r]);return t&&e.length>0&&n.push({type:`text`,value:`
`}),n}function sf(e){let t=0,n=e.charCodeAt(t);for(;n===9||n===32;)t++,n=e.charCodeAt(t);return e.slice(t)}function cf(e,t){let n=tf(e,t),r=n.one(e,void 0),i=id(n),a=Array.isArray(r)?{type:`root`,children:r}:r||{type:`root`,children:[]};return i&&(`children`in a,a.children.push({type:`text`,value:`
`},i)),a}function lf(e,t){return e&&`run`in e?async function(n,r){let i=cf(n,{file:r,...t});await e.run(i,r)}:function(n,r){return cf(n,{file:r,...e||t})}}function uf(e){if(e)throw e}var df=n(((e,t)=>{var n=Object.prototype.hasOwnProperty,r=Object.prototype.toString,i=Object.defineProperty,a=Object.getOwnPropertyDescriptor,o=function(e){return typeof Array.isArray==`function`?Array.isArray(e):r.call(e)===`[object Array]`},s=function(e){if(!e||r.call(e)!==`[object Object]`)return!1;var t=n.call(e,`constructor`),i=e.constructor&&e.constructor.prototype&&n.call(e.constructor.prototype,`isPrototypeOf`);if(e.constructor&&!t&&!i)return!1;for(var a in e);return a===void 0||n.call(e,a)},c=function(e,t){i&&t.name===`__proto__`?i(e,t.name,{enumerable:!0,configurable:!0,value:t.newValue,writable:!0}):e[t.name]=t.newValue},l=function(e,t){if(t===`__proto__`){if(!n.call(e,t))return;if(a)return a(e,t).value}return e[t]};t.exports=function e(){var t,n,r,i,a,u,d=arguments[0],f=1,p=arguments.length,m=!1;for(typeof d==`boolean`&&(m=d,d=arguments[1]||{},f=2),(d==null||typeof d!=`object`&&typeof d!=`function`)&&(d={});f<p;++f)if((t=arguments[f])!=null)for(n in t)r=l(d,n),i=l(t,n),d!==i&&(m&&i&&(s(i)||(a=o(i)))?(a?(a=!1,u=r&&o(r)?r:[]):u=r&&s(r)?r:{},c(d,{name:n,newValue:e(m,u,i)})):i!==void 0&&c(d,{name:n,newValue:i}));return d}}));function ff(e){if(typeof e!=`object`||!e)return!1;let t=Object.getPrototypeOf(e);return(t===null||t===Object.prototype||Object.getPrototypeOf(t)===null)&&!(Symbol.toStringTag in e)&&!(Symbol.iterator in e)}function pf(){let e=[],t={run:function(...t){let n=-1,r=t.pop();if(typeof r!=`function`)throw TypeError(`Expected function as last argument, not `+r);i(null,...t);function i(a,...o){let s=e[++n],c=-1;if(a)r(a);else{for(;++c<t.length;)(o[c]===null||o[c]===void 0)&&(o[c]=t[c]);t=o,s?mf(s,i)(...o):r(null,...o)}}},use:function(n){if(typeof n!=`function`)throw TypeError("Expected `middelware` to be a function, not "+n);return e.push(n),t}};return t}function mf(e,t){let n;return function(...t){let a=e.length>t.length,o;a&&t.push(r);try{o=e.apply(this,t)}catch(e){let t=e;if(a&&n)throw t;return r(t)}a||(o&&o.then&&typeof o.then==`function`?o.then(i,r):o instanceof Error?r(o):i(o))};function r(e,...r){n||(n=!0,t(e,...r))}function i(e){r(null,e)}}var q={basename:function(e,t){if(t!==void 0&&typeof t!=`string`)throw TypeError(`"ext" argument must be a string`);_f(e);let n=0,r=-1,i=e.length,a;if(t===void 0||t.length===0||t.length>e.length){for(;i--;)if(e.codePointAt(i)===47){if(a){n=i+1;break}}else r<0&&(a=!0,r=i+1);return r<0?``:e.slice(n,r)}if(t===e)return``;let o=-1,s=t.length-1;for(;i--;)if(e.codePointAt(i)===47){if(a){n=i+1;break}}else o<0&&(a=!0,o=i+1),s>-1&&(e.codePointAt(i)===t.codePointAt(s--)?s<0&&(r=i):(s=-1,r=o));return n===r?r=o:r<0&&(r=e.length),e.slice(n,r)},dirname:function(e){if(_f(e),e.length===0)return`.`;let t=-1,n=e.length,r;for(;--n;)if(e.codePointAt(n)===47){if(r){t=n;break}}else r||=!0;return t<0?e.codePointAt(0)===47?`/`:`.`:t===1&&e.codePointAt(0)===47?`//`:e.slice(0,t)},extname:function(e){_f(e);let t=e.length,n=-1,r=0,i=-1,a=0,o;for(;t--;){let s=e.codePointAt(t);if(s===47){if(o){r=t+1;break}}else n<0&&(o=!0,n=t+1),s===46?i<0?i=t:a!==1&&(a=1):i>-1&&(a=-1)}return i<0||n<0||a===0||a===1&&i===n-1&&i===r+1?``:e.slice(i,n)},join:function(...e){let t=-1,n;for(;++t<e.length;)_f(e[t]),e[t]&&(n=n===void 0?e[t]:n+`/`+e[t]);return n===void 0?`.`:hf(n)},sep:`/`};function hf(e){_f(e);let t=e.codePointAt(0)===47,n=gf(e,!t);return n.length===0&&!t&&(n=`.`),n.length>0&&e.codePointAt(e.length-1)===47&&(n+=`/`),t?`/`+n:n}function gf(e,t){let n=``,r=0,i=-1,a=0,o=-1,s,c;for(;++o<=e.length;){if(o<e.length)s=e.codePointAt(o);else if(s===47)break;else s=47;if(s===47){if(i!==o-1&&a!==1){if(i!==o-1&&a===2){if(n.length<2||r!==2||n.codePointAt(n.length-1)!==46||n.codePointAt(n.length-2)!==46){if(n.length>2){if((c=n.lastIndexOf(`/`))!==n.length-1){c<0?(n=``,r=0):(n=n.slice(0,c),r=n.length-1-n.lastIndexOf(`/`)),i=o,a=0;continue}}else if(n.length>0){n=``,r=0,i=o,a=0;continue}}t&&(n=n.length>0?n+`/..`:`..`,r=2)}else n.length>0?n+=`/`+e.slice(i+1,o):n=e.slice(i+1,o),r=o-i-1}i=o,a=0}else s===46&&a>-1?a++:a=-1}return n}function _f(e){if(typeof e!=`string`)throw TypeError(`Path must be a string. Received `+JSON.stringify(e))}var ep={cwd:function(){return`/`}};function tp(e){return!!(typeof e==`object`&&e&&`href`in e&&e.href&&`protocol`in e&&e.protocol&&e.auth===void 0)}function np(e){if(typeof e==`string`)e=new URL(e);else if(!tp(e)){let t=TypeError('The "path" argument must be of type string or an instance of URL. Received `'+e+"`");throw t.code=`ERR_INVALID_ARG_TYPE`,t}if(e.protocol!==`file:`){let e=TypeError(`The URL must be of scheme file`);throw e.code=`ERR_INVALID_URL_SCHEME`,e}return rp(e)}function rp(e){if(e.hostname!==``){let e=TypeError(`File URL host must be "localhost" or empty on darwin`);throw e.code=`ERR_INVALID_FILE_URL_HOST`,e}let t=e.pathname,n=-1;for(;++n<t.length;)if(t.codePointAt(n)===37&&t.codePointAt(n+1)===50){let e=t.codePointAt(n+2);if(e===70||e===102){let e=TypeError(`File URL path must not include encoded / characters`);throw e.code=`ERR_INVALID_FILE_URL_PATH`,e}}return decodeURIComponent(t)}var ip=[`history`,`path`,`basename`,`stem`,`extname`,`dirname`],ap=class{constructor(e){let t;t=e?tp(e)?{path:e}:typeof e==`string`||lp(e)?{value:e}:e:{},this.cwd=`cwd`in t?``:ep.cwd(),this.data={},this.history=[],this.messages=[],this.value,this.map,this.result,this.stored;let n=-1,r;for(;++n<ip.length;){let e=ip[n];e in t&&t[e]!==void 0&&t[e]!==null&&(this[e]=e===`history`?[...t[e]]:t[e])}for(r in t)ip.includes(r)||(this[r]=t[r])}get basename(){return typeof this.path==`string`?q.basename(this.path):void 0}set basename(e){sp(e,`basename`),op(e,`basename`),this.path=q.join(this.dirname||``,e)}get dirname(){return typeof this.path==`string`?q.dirname(this.path):void 0}set dirname(e){cp(this.basename,`dirname`),this.path=q.join(e||``,this.basename)}get extname(){return typeof this.path==`string`?q.extname(this.path):void 0}set extname(e){if(op(e,`extname`),cp(this.dirname,`extname`),e){if(e.codePointAt(0)!==46)throw Error("`extname` must start with `.`");if(e.includes(`.`,1))throw Error("`extname` cannot contain multiple dots")}this.path=q.join(this.dirname,this.stem+(e||``))}get path(){return this.history[this.history.length-1]}set path(e){tp(e)&&(e=np(e)),sp(e,`path`),this.path!==e&&this.history.push(e)}get stem(){return typeof this.path==`string`?q.basename(this.path,this.extname):void 0}set stem(e){sp(e,`stem`),op(e,`stem`),this.path=q.join(this.dirname||``,e+(this.extname||``))}fail(e,t,n){let r=this.message(e,t,n);throw r.fatal=!0,r}info(e,t,n){let r=this.message(e,t,n);return r.fatal=void 0,r}message(e,t,n){let r=new pn(e,t,n);return this.path&&(r.name=this.path+`:`+r.name,r.file=this.path),r.fatal=!1,this.messages.push(r),r}toString(e){return this.value===void 0?``:typeof this.value==`string`?this.value:new TextDecoder(e||void 0).decode(this.value)}};function op(e,t){if(e&&e.includes(q.sep))throw Error("`"+t+"` cannot be a path: did not expect `"+q.sep+"`")}function sp(e,t){if(!e)throw Error("`"+t+"` cannot be empty")}function cp(e,t){if(!e)throw Error("Setting `"+t+"` requires `path` to be set too")}function lp(e){return!!(e&&typeof e==`object`&&`byteLength`in e&&`byteOffset`in e)}var up=(function(e){let t=this.constructor.prototype,n=t[e],r=function(){return n.apply(r,arguments)};return Object.setPrototypeOf(r,t),r}),dp=c(df(),1),fp={}.hasOwnProperty,pp=new class e extends up{constructor(){super(`copy`),this.Compiler=void 0,this.Parser=void 0,this.attachers=[],this.compiler=void 0,this.freezeIndex=-1,this.frozen=void 0,this.namespace={},this.parser=void 0,this.transformers=pf()}copy(){let t=new e,n=-1;for(;++n<this.attachers.length;){let e=this.attachers[n];t.use(...e)}return t.data((0,dp.default)(!0,{},this.namespace)),t}data(e,t){return typeof e==`string`?arguments.length===2?(gp(`data`,this.frozen),this.namespace[e]=t,this):fp.call(this.namespace,e)&&this.namespace[e]||void 0:e?(gp(`data`,this.frozen),this.namespace=e,this):this.namespace}freeze(){if(this.frozen)return this;let e=this;for(;++this.freezeIndex<this.attachers.length;){let[t,...n]=this.attachers[this.freezeIndex];if(n[0]===!1)continue;n[0]===!0&&(n[0]=void 0);let r=t.call(e,...n);typeof r==`function`&&this.transformers.use(r)}return this.frozen=!0,this.freezeIndex=1/0,this}parse(e){this.freeze();let t=tm(e),n=this.parser||this.Parser;return mp(`parse`,n),n(String(t),t)}process(e,t){let n=this;return this.freeze(),mp(`process`,this.parser||this.Parser),hp(`process`,this.compiler||this.Compiler),t?r(void 0,t):new Promise(r);function r(r,i){let a=tm(e),o=n.parse(a);n.run(o,a,function(e,t,r){if(e||!t||!r)return s(e);let i=t,a=n.stringify(i,r);nm(a)?r.value=a:r.result=a,s(e,r)});function s(e,n){e||!n?i(e):r?r(n):t(void 0,n)}}}processSync(e){let t=!1,n;return this.freeze(),mp(`processSync`,this.parser||this.Parser),hp(`processSync`,this.compiler||this.Compiler),this.process(e,function(e,r){t=!0,uf(e),n=r}),em(`processSync`,`process`,t),n}run(e,t,n){_p(e),this.freeze();let r=this.transformers;return!n&&typeof t==`function`&&(n=t,t=void 0),n?i(void 0,n):new Promise(i);function i(i,a){let o=tm(t);r.run(e,o,function(t,r,o){let s=r||e;t?a(t):i?i(s):n(void 0,s,o)})}}runSync(e,t){let n=!1,r;return this.run(e,t,function(e,t){uf(e),r=t,n=!0}),em(`runSync`,`run`,n),r}stringify(e,t){this.freeze();let n=tm(t),r=this.compiler||this.Compiler;return hp(`stringify`,r),_p(e),r(e,n)}use(e,...t){let n=this.attachers,r=this.namespace;if(gp(`use`,this.frozen),e!=null){if(typeof e==`function`)s(e,t);else if(typeof e==`object`)Array.isArray(e)?o(e):a(e);else throw TypeError("Expected usable value, not `"+e+"`")}return this;function i(e){if(typeof e==`function`)s(e,[]);else if(typeof e==`object`){if(Array.isArray(e)){let[t,...n]=e;s(t,n)}else a(e)}else throw TypeError("Expected usable value, not `"+e+"`")}function a(e){if(!(`plugins`in e)&&!(`settings`in e))throw Error("Expected usable value but received an empty preset, which is probably a mistake: presets typically come with `plugins` and sometimes with `settings`, but this has neither");o(e.plugins),e.settings&&(r.settings=(0,dp.default)(!0,r.settings,e.settings))}function o(e){let t=-1;if(e!=null){if(Array.isArray(e))for(;++t<e.length;)i(e[t]);else throw TypeError("Expected a list of plugins, not `"+e+"`")}}function s(e,t){let r=-1,i=-1;for(;++r<n.length;)if(n[r][0]===e){i=r;break}if(i===-1)n.push([e,...t]);else if(t.length>0){let[r,...a]=t,o=n[i][1];ff(o)&&ff(r)&&(r=(0,dp.default)(!0,o,r)),n[i]=[e,r,...a]}}}}().freeze();function mp(e,t){if(typeof t!=`function`)throw TypeError("Cannot `"+e+"` without `parser`")}function hp(e,t){if(typeof t!=`function`)throw TypeError("Cannot `"+e+"` without `compiler`")}function gp(e,t){if(t)throw Error("Cannot call `"+e+"` on a frozen processor.\nCreate a new processor first, by calling it: use `processor()` instead of `processor`.")}function _p(e){if(!ff(e)||typeof e.type!=`string`)throw TypeError("Expected node, got `"+e+"`")}function em(e,t,n){if(!n)throw Error("`"+e+"` finished async. Use `"+t+"` instead")}function tm(e){return e&&typeof e==`object`&&`message`in e&&`messages`in e?e:new ap(e)}function nm(e){return typeof e==`string`||!!(e&&typeof e==`object`&&`byteLength`in e&&`byteOffset`in e)}var rm=[],im={allowDangerousHtml:!0},am=/^(https?|ircs?|mailto|xmpp)$/i,om=[{from:`astPlugins`,id:`remove-buggy-html-in-markdown-parser`},{from:`allowDangerousHtml`,id:`remove-buggy-html-in-markdown-parser`},{from:`allowNode`,id:`replace-allownode-allowedtypes-and-disallowedtypes`,to:`allowElement`},{from:`allowedTypes`,id:`replace-allownode-allowedtypes-and-disallowedtypes`,to:`allowedElements`},{from:`className`,id:`remove-classname`},{from:`disallowedTypes`,id:`replace-allownode-allowedtypes-and-disallowedtypes`,to:`disallowedElements`},{from:`escapeHtml`,id:`remove-buggy-html-in-markdown-parser`},{from:`includeElementIndex`,id:`#remove-includeelementindex`},{from:`includeNodeIndex`,id:`change-includenodeindex-to-includeelementindex`},{from:`linkTarget`,id:`remove-linktarget`},{from:`plugins`,id:`change-plugins-to-remarkplugins`,to:`remarkPlugins`},{from:`rawSourcePos`,id:`#remove-rawsourcepos`},{from:`renderers`,id:`change-renderers-to-components`,to:`components`},{from:`source`,id:`change-source-to-children`,to:`children`},{from:`sourcePos`,id:`#remove-sourcepos`},{from:`transformImageUri`,id:`#add-urltransform`,to:`urlTransform`},{from:`transformLinkUri`,id:`#add-urltransform`,to:`urlTransform`}];function sm(e){let t=function(e){let t=e.rehypePlugins||rm,n=e.remarkPlugins||rm,r=e.remarkRehypeOptions?{...e.remarkRehypeOptions,...im}:im;return pp().use(ml).use(n).use(lf,r).use(t)}(e),n=function(e){let t=e.children||``,n=new ap;return typeof t==`string`?n.value=t:``+t,n}(e);return cm(t.runSync(t.parse(n),n),e)}function cm(e,t){let n=t.allowedElements,r=t.allowElement,i=t.components,a=t.disallowedElements,o=t.skipHtml,s=t.unwrapDisallowed,c=t.urlTransform||lm;for(let e of om)Object.hasOwn(t,e.from)&&``+e.from+(e.to?"use `"+e.to+"` instead":`remove it`)+e.id;return md(e,function(e,t,i){if(e.type===`raw`&&i&&typeof t==`number`)return o?i.children.splice(t,1):i.children[t]={type:`text`,value:e.value},t;if(e.type===`element`){let t;for(t in ri)if(Object.hasOwn(ri,t)&&Object.hasOwn(e.properties,t)){let n=e.properties[t],r=ri[t];(r===null||r.includes(e.tagName))&&(e.properties[t]=c(String(n||``),t,e))}}if(e.type===`element`){let o=n?!n.includes(e.tagName):a?a.includes(e.tagName):!1;if(!o&&r&&typeof t==`number`&&(o=!r(e,t,i)),o&&i&&typeof t==`number`)return s&&e.children?i.children.splice(t,1,...e.children):i.children.splice(t,1),t}}),rr(e,{Fragment:g.Fragment,components:i,ignoreInvalidStyle:!0,jsx:g.jsx,jsxs:g.jsxs,passKeys:!0,passNode:!0})}function lm(e){let t=e.indexOf(`:`),n=e.indexOf(`?`),r=e.indexOf(`#`),i=e.indexOf(`/`);return t===-1||i!==-1&&t>i||n!==-1&&t>n||r!==-1&&t>r||am.test(e.slice(0,t))?e:``}function um(e,t){let n=String(e);if(typeof t!=`string`)throw TypeError(`Expected character`);let r=0,i=n.indexOf(t);for(;i!==-1;)r++,i=n.indexOf(t,i+t.length);return r}function dm(e,t,n){let r=ad((n||{}).ignore||[]),i=fm(t),a=-1;for(;++a<i.length;)fd(e,o);function o(e,t,n){if(e.type===`text`&&typeof n==`number`)return s(e,t,n);if(r(e,n,t[t.length-1]))return dd}function s(e,t,n){let r=t[t.length-1],o=i[a][0],s=i[a][1],c=0,l=!1,u=[];o.lastIndex=0;let d=o.exec(e.value);for(;d;){let n=d.index,r={index:d.index,input:d.input,stack:[...t,e]},i=s(...d,r);if(typeof i==`string`&&(i=i.length>0?{type:`text`,value:i}:void 0),i!==!1){if(c!==n&&f({type:`text`,value:e.value.slice(c,n)}),Array.isArray(i))for(let e of i)f(e);else i&&f(i);c=n+d[0].length,l=!0}if(i===!1||d[0].length===0){let t=e.value.codePointAt(n)||0;o.lastIndex=n+(/[uv]/.test(o.flags)&&t>65535?2:1)}if(!o.global)break;d=o.exec(e.value)}return l?(c<e.value.length&&f({type:`text`,value:e.value.slice(c)}),r.children.splice(n,1,...u)):u=[e],n+u.length;function f(e){let t=u[u.length-1];t&&t.type===`text`&&e.type===`text`?t.value+=e.value:u.push(e)}}}function fm(e){if(!Array.isArray(e))throw TypeError(`Expected find and replace tuple or list of tuples`);let t=[],n=!e[0]||Array.isArray(e[0])?e:[e],r=-1;for(;++r<n.length;){let e=n[r];t.push([pm(e[0]),mm(e[1])])}return t}function pm(e){return typeof e==`string`?new RegExp(function(e){if(typeof e!=`string`)throw TypeError(`Expected a string`);return e.replace(/[|\\{}()[\]^$+*?.]/g,`\\$&`).replace(/-/g,`\\x2d`)}(e),`g`):e}function mm(e){return typeof e==`function`?e:function(){return e}}var hm=`phrasing`,gm=[`autolink`,`link`,`image`,`label`];function _m(e){this.enter({type:`link`,title:null,url:``,children:[],position:void 0},e)}function eh(e){this.config.enter.autolinkProtocol.call(this,e)}function th(e){this.config.exit.autolinkProtocol.call(this,e)}function nh(e){this.config.exit.data.call(this,e);let t=this.stack[this.stack.length-1];t.type,t.url=`http://`+this.sliceSerialize(e)}function rh(e){this.config.exit.autolinkEmail.call(this,e)}function ih(e){this.exit(e)}function ah(e){dm(e,[[/(?<![\da-z])(https?:\/\/|www(?=\.))([\w-]*\.[\w\-.]*)([^\t\n\r ]*)/gi,oh],[/(?<![\w+\-.@])xmpp:([\w+\-.]+)@([\w-]+(?:\.[\w-]+)+)(\/(?:[\w\-/]|\.(?=[\dA-Za-z]))*)?/g,lh],[/(?<![\w+\-.@])mailto:([\w+\-.]+)@([\w-]+(?:\.[\w-]+)+)/g,ch],[/(?<![\w+\-.]|(?:^|[^\d@A-Za-z])(?:mailto|xmpp):)([\w+\-.]+)@([\w-]+(?:\.[\w-]+)+)/g,sh]],{ignore:[`link`,`linkReference`]})}function oh(e,t,n,r,i){if(!function(e){let t=e.input.charCodeAt(e.index-1);return e.index===0||ra(t)||na(t)}(i))return!1;let a=``;if(/^w/i.test(t)&&(n=t+n,t=``,a=`http://`),na(n.charCodeAt(0))||!uh(n))return!1;let o=dh(n+r),s={type:`link`,title:null,url:a+t+o[0],children:[{type:`text`,value:t+o[0],position:void 0}],position:void 0};return o[1]?[s,{type:`text`,value:o[1],position:void 0}]:s}function sh(e,t,n){return!/[\d\-_]$/.test(n)&&{type:`link`,title:null,url:`mailto:`+t+`@`+n,children:[{type:`text`,value:t+`@`+n,position:void 0}],position:void 0}}function ch(e,t,n){if(/[\d\-_]$/.test(n))return!1;let r=`mailto:`+t+`@`+n;return{type:`link`,title:null,url:r,children:[{type:`text`,value:r,position:void 0}],position:void 0}}function lh(e,t,n,r,i){if(/[\d\-_]$/.test(n)||r&&(!/[A-Za-z]$/.test(r)||i.input.charAt(i.index+e.length)===`@`))return!1;let a=`xmpp:`+t+`@`+n+(r||``);return{type:`link`,title:null,url:a,children:[{type:`text`,value:a,position:void 0}],position:void 0}}function uh(e){let t=e.split(`.`);return!(t.length<2||t[t.length-1]&&(/_/.test(t[t.length-1])||!/[\dA-Za-z]/.test(t[t.length-1]))||t[t.length-2]&&(/_/.test(t[t.length-2])||!/[\dA-Za-z]/.test(t[t.length-2])))}function dh(e){let t=e.length;for(;t>0;){let n=e.charCodeAt(t-1);if(n===33||n===34||n===38||n===39||n===41||n===44||n===46||n===58||n===59||n===60||n===62||n===63||n===93||n===125)t--;else break}if(t===e.length)return[e,void 0];let n=e.slice(t);e=e.slice(0,t);let r=n.indexOf(`)`),i=um(e,`(`),a=um(e,`)`);for(;r!==-1&&i>a;)e+=n.slice(0,r+1),n=n.slice(r+1),r=n.indexOf(`)`),a++;return[e,n]}ng.peek=function(){return`[`};function fh(){this.buffer()}function ph(e){this.enter({type:`footnoteReference`,identifier:``,label:``},e)}function mh(){this.buffer()}function hh(e){this.enter({type:`footnoteDefinition`,identifier:``,label:``,children:[]},e)}function gh(e){let t=this.resume(),n=this.stack[this.stack.length-1];n.type,n.identifier=I(this.sliceSerialize(e)).toLowerCase(),n.label=t}function _h(e){this.exit(e)}function eg(e){let t=this.resume(),n=this.stack[this.stack.length-1];n.type,n.identifier=I(this.sliceSerialize(e)).toLowerCase(),n.label=t}function tg(e){this.exit(e)}function ng(e,t,n,r){let i=n.createTracker(r),a=i.move(`[^`),o=n.enter(`footnoteReference`),s=n.enter(`reference`);return a+=i.move(n.safe(n.associationId(e),{after:`]`,before:a})),s(),o(),a+=i.move(`]`)}function rg(e){let t=!1;return e&&e.firstLineBlank&&(t=!0),{handlers:{footnoteDefinition:function(e,n,r,i){let a=r.createTracker(i),o=a.move(`[^`),s=r.enter(`footnoteDefinition`),c=r.enter(`label`);return o+=a.move(r.safe(r.associationId(e),{before:o,after:`]`})),c(),o+=a.move(`]:`),e.children&&e.children.length>0&&(a.shift(4),o+=a.move((t?`
`:` `)+r.indentLines(r.containerFlow(e,a.current()),t?ag:ig))),s(),o},footnoteReference:ng},unsafe:[{character:`[`,inConstruct:[`label`,`phrasing`,`reference`]}]}}function ig(e,t,n){return t===0?e:ag(e,t,n)}function ag(e,t,n){return(n?``:`    `)+e}var og=[`autolink`,`destinationLiteral`,`destinationRaw`,`reference`,`titleQuote`,`titleApostrophe`];lg.attention=function(){return{construct:`strikethrough`,markers:[`~`],sizes:[2,1]}},lg.peek=function(){return`~`};function sg(e){this.enter({type:`delete`,children:[],position:void 0},e)}function cg(e){this.exit(e)}function lg(e,t,n,r){let i=n.createTracker(r),a=n.stack.includes(`strikethrough`)?`~`:`~~`,o=n.enter(`strikethrough`),s=i.move(a);return s+=n.containerPhrasing(e,{...i.current(),before:s,after:`~`}),s+=i.move(a),o(),s}function ug(e){return e.length}function dg(e,t){let n=t||{},r=(n.align||[]).concat(),i=n.stringLength||ug,a=[],o=[],s=[],c=[],l=0,u=-1;for(;++u<e.length;){let t=[],r=[],a=-1;for(e[u].length>l&&(l=e[u].length);++a<e[u].length;){let o=fg(e[u][a]);if(n.alignDelimiters!==!1){let e=i(o);r[a]=e,(c[a]===void 0||e>c[a])&&(c[a]=e)}t.push(o)}o[u]=t,s[u]=r}let d=-1;if(typeof r==`object`&&`length`in r)for(;++d<l;)a[d]=pg(r[d]);else{let e=pg(r);for(;++d<l;)a[d]=e}d=-1;let f=[],p=[];for(;++d<l;){let e=a[d],t=``,r=``;e===99?(t=`:`,r=`:`):e===108?t=`:`:e===114&&(r=`:`);let i=n.alignDelimiters===!1?1:Math.max(1,c[d]-t.length-r.length),o=t+`-`.repeat(i)+r;n.alignDelimiters!==!1&&((i=t.length+i+r.length)>c[d]&&(c[d]=i),p[d]=i),f[d]=o}o.splice(1,0,f),s.splice(1,0,p),u=-1;let m=[];for(;++u<o.length;){let e=o[u],t=s[u],r=n.fillRows===!1?Math.max(1,o[u===1?0:u].length):l;d=-1;let i=[];for(;++d<r;){let o=e[d]||``,s=``,l=``;if(n.alignDelimiters!==!1){let e=c[d]-(t[d]||0),n=a[d];if(n===114)s=` `.repeat(e);else if(n===99){let t=e/2;e%2?(s=` `.repeat(t+.5),l=` `.repeat(t-.5)):(s=` `.repeat(t),l=s)}else l=` `.repeat(e)}n.delimiterStart!==!1&&!d&&i.push(`|`),n.padding===!1||n.alignDelimiters===!1&&o===``||n.delimiterStart===!1&&!d||i.push(` `),n.alignDelimiters!==!1&&i.push(s),i.push(o),n.alignDelimiters!==!1&&i.push(l),n.padding!==!1&&i.push(` `),(n.delimiterEnd!==!1||d!==r-1)&&i.push(`|`)}m.push(n.delimiterEnd===!1?i.join(``).replace(/ +$/,``):i.join(``))}return m.join(`
`)}function fg(e){return e==null?``:String(e)}function pg(e){let t=typeof e==`string`?e.codePointAt(0):0;return t===67||t===99?99:t===76||t===108?108:t===82||t===114?114:0}var mg=ad([`break`,`delete`,`emphasis`,`footnote`,`footnoteReference`,`image`,`imageReference`,`inlineCode`,`inlineMath`,`link`,`linkReference`,`mdxJsxTextElement`,`mdxTextExpression`,`strong`,`text`,`textDirective`]);function hg(e,t,n){return`>`+(n?``:` `)+e}function gg(e,t){return _g(e,t.inConstruct,!0)&&!_g(e,t.notInConstruct,!1)}function _g(e,t,n){if(typeof t==`string`&&(t=[t]),!t||t.length===0)return n;let r=-1;for(;++r<t.length;)if(e.includes(t[r]))return!0;return!1}function e_(e,t,n,r){let i=-1;for(;++i<n.unsafe.length;){let e=n.unsafe[i];if(e.character===`
`&&!e.before&&!e.after&&gg(n.stack,e))return/[\t ]/.test(r.before)?``:` `}return`\\
`}function t_(e,t){let n=String(e),r=n.indexOf(t),i=r,a=0,o=0;if(typeof t!=`string`)throw TypeError(`Expected substring`);for(;r!==-1;)r===i?++a>o&&(o=a):a=1,i=r+t.length,r=n.indexOf(t,i);return o}function n_(e){let t=e.options.fence||"`";if(t!=="`"&&t!==`~`)throw Error("Cannot serialize code with `"+t+"` for `options.fence`, expected `` ` `` or `~`");return t}function r_(e,t,n){return(n?``:`    `)+e}function i_(e){let t=e.options.quote||`"`;if(t!==`"`&&t!==`'`)throw Error("Cannot serialize title with `"+t+"` for `options.quote`, expected `\"`, or `'`");return t}function a_(e){let t=e.options.emphasis||`*`;if(t!==`*`&&t!==`_`)throw Error("Cannot serialize emphasis with `"+t+"` for `options.emphasis`, expected `*`, or `_`");return t}function o_(e){let t=e.codePointAt(0);return t===void 0?``:String.fromCodePoint(t)}function s_(e){let t=e.codePointAt(e.length-2);return t!==void 0&&t>65535?e.slice(-2):e.slice(-1)}function c_(e){return`&#x`+e.toString(16).toUpperCase()+`;`}function l_(e,t,n){let r=W(e),i=W(t);return r===void 0?i===void 0?n===`_`?{inside:!0,outside:!0}:{inside:!1,outside:!1}:i===1?{inside:!0,outside:!0}:{inside:!1,outside:!0}:r===1?i===void 0?{inside:!1,outside:!1}:i===1?{inside:!0,outside:!0}:{inside:!1,outside:!1}:i===void 0?{inside:!1,outside:!1}:i===1?{inside:!0,outside:!1}:{inside:!1,outside:!1}}function u_(e){let t=0,n=e.charCodeAt(t);for(;n===9||n===32;)n=e.charCodeAt(++t);if(n!==60)return;if((n=e.charCodeAt(++t))===33)return(n=e.charCodeAt(++t))===45?2:n===91?5:L(n)?4:void 0;if(n===63)return 3;let r=n===47;if(r&&(n=e.charCodeAt(++t)),!L(n))return;let i=t;for(;n===45||R(n);)n=e.charCodeAt(++t);let a=e.slice(i,t).toLowerCase();return!r&&n!==47&&is.includes(a)?1:rs.includes(a)?6:7}var d_=new Map([[`*`,!1],[`_`,!0]]);function f_(e,t,n){let r=new Set;for(let i of e){let e=n.get(i);if(e&&i.attention&&t.some(e=>e.attention===i.attention))for(let t of e.tokens)r.add(t.attention)}let i=[];for(let t of e)t.attention&&r.delete(t.attention)&&i.push(t.attention);return i.reverse(),i}function p_(e,t,n){let r=[],i=new Map,a=new Map,o=0;for(;o<e.length;){if(!e[o].attention){o++;continue}let s=e[o].value.charAt(0),c=d_.get(s),l=o+1;for(;l<e.length&&e[l].attention&&e[l].value.charAt(0)===s;)l++;let u=o?e[o-1].value:t,d=W(u.charCodeAt(u.length-1)),f=W((l<e.length?e[l].value:n).charCodeAt(0)),p=!f||f===2&&!!d,m=!d||d===2&&!!f,h={tokens:e.slice(o,l),markers:[],start:0,end:0,open:c?p&&(!!d||!m):p,close:c?m&&(!!f||!p):m,split:c!==void 0};for(let e of h.tokens){i.set(e,[...h.tokens]),a.set(e,h);let t=e.value.length;for(;t--;)h.markers.push(e)}h.end=h.markers.length,r.push(h),o=l}for(g_(r,i),o=-1;++o<e.length;){let t=i.get(e[o]);if(t)return{attention:f_(e,t,a),index:o}}}function m_(e,t){let n=e[t?0:e.length-1];if(!n||n.attention)return;let r=t?o_(n.value):s_(n.value),i=c_(r.codePointAt(0));if(t)n.value=i+n.value.slice(r.length);else{let e=n.value.slice(0,n.value.length-r.length),t=0;for(;e.charCodeAt(e.length-1-t)===92;)t++;t%2&&(e+=`\\`),n.value=e+i}}function h_(e,t,n,r,i){for(let a of n.attention){let o=t.get(a)||a.sequences[0];for(let s of a.sequences){if(s===o)continue;let c=new Map(t);c.set(a,s);let l=i1(e,c,r,i),u=p_(l,r,i);if(!u||u.index>n.index)return{chosen:c,mistake:u,tokens:l}}}}function g_(e,t){let n=new Map;for(let r of e){let e=r.tokens[0].value.charAt(0),i=n.get(e);i||(i=[],n.set(e,i));let a=r.close?i.length:0;for(;a--&&r.start<r.end;){let e=i[a],n=e.end-e.start,o=r.end-r.start;if(r.split?(e.close||r.open)&&o%3&&!((n+o)%3):n!==e.markers.length||n!==o)continue;let s=r.split?n>1&&o>1?2:1:o,c=e.markers.slice(e.end-s,e.end),l=r.markers.slice(r.start,r.start+s),u=c[0],d=l[0];if(u===c[s-1]&&u.value.length===s&&d===l[s-1]&&d.value.length===s&&u.attention===d.attention)t.delete(u),t.delete(d);else{let e=[...new Set([...c,...l])];for(let n of e){let r=t.get(n);r&&r.push(...e)}}e.end-=s,r.start+=s,e.start===e.end&&i.splice(a,1),a=i.length}r.open&&r.start<r.end&&i.push(r)}}function __(e,t,n){if(t.length===0)throw Error("Cannot serialize `"+e+"` as attention without markers, expected one or more markers");if(n.length===0)throw Error("Cannot serialize `"+e+"` as attention without sizes, expected one or more sizes");for(let t of n)if(!Number.isSafeInteger(t)||t<1)throw Error("Cannot serialize `"+e+"` as attention with `"+t+"` as size, expected positive integer");let r=[];for(let i of t){if(i.length!==1)throw Error("Cannot serialize `"+e+"` as attention with `"+i+"` as marker, expected a single ascii character");if(!ta(i.charCodeAt(0)))throw Error("Cannot serialize `"+e+"` as attention with `"+i+"` as marker, expected ascii punctuation");for(let e of n)r.push(i.repeat(e))}return r}function e1(e,t,n){let r=t.indexStack,i=e.children||[],a=[],o=-1,s=n.before;r.push(-1);let c=t.createTracker(n);for(;++o<i.length;){let l=i[o],u;if(r[r.length-1]=o,o+1<i.length){let n=t.handle.handlers[i[o+1].type];n&&n.peek&&(n=n.peek),u=n?o_(n(i[o+1],e,t,{before:``,after:``,...c.current()})):``}else u=n.after;let d=a[a.length-1];typeof d==`string`&&(s===`\r`||s===`
`)&&l.type===`html`&&u_(l.value)!==7&&(a[a.length-1]=d.replace(/(\r?\n|\r)$/,` `),s=` `,(c=t.createTracker(n)).move(a1(a,n.before,n.after)));let f=t.handle.handlers[l.type];if(f&&f.attention){let e=t1(l,f.attention,t,c);if(!e)continue;a.push(e),s=s_(e.sequences[0])}else{let n=t.handle(l,e,t,{...c.current(),after:u,before:s});if(!n)continue;c.move(n),a.push(n),s=s_(n)}}return r.pop(),a}function t1(e,t,n,r){let{construct:i,markers:a,sizes:o}=t(e,n),s=__(e.type,a,o),c=s[0],l=n.enter(i),u=n.createTracker(r.current());u.move(c);let d=e1(e,n,{...u.current(),before:c,after:c});if(l(),d.length!==0)return r.move(c),r.move(a1(d,c,c)),r.move(c),{children:d,sequences:s}}function n1(e,t,n,r){let i=i1(e,t,n,r),a=p_(i,n,r);for(;a;){let o=h_(e,t,a,n,r);if(!o)return;t=o.chosen,i=o.tokens,a=o.mistake}return i}function r1(e,t,n,r){let i=n,a=-1;for(;++a<e.length;){let o=e[a];if(typeof o==`string`){i=``;continue}let s=a===e.length-1?r:``,c=o.sequences.find(function(t){let r=t.charAt(0);return r!==i.charAt(0)&&r!==s.charAt(0)||e.length===1&&d_.has(r)&&t.length>n.length})||o.sequences[0];c!==o.sequences[0]&&t.set(o,c),r1(o.children,t,c,c),i=c}}function i1(e,t,n,r){let i=[],a,o=s_(n),s=-1;for(;++s<e.length;){let n=e[s];if(typeof n==`string`){let e={value:n,attention:void 0};a&&a===o_(n)&&m_([e],!0),a=void 0,i.push(e),e.value&&(o=s_(e.value));continue}let c=t.get(n)||n.sequences[0],l=c.charAt(0),u=e[s+1],d=o,f=o_(u===void 0?r:typeof u==`string`?u:t.get(u)||u.sequences[0]),p=i1(n.children,t,c,c),m=p.length;for(;m&&p[m-1].value===`\\
`;)m--;let h=p.splice(m);if(h.length>0&&(f=`\\`),p.length===0){i.push(...h),o=`
`;continue}let g=p[0].value,_=l_(d.charCodeAt(d.length-1),g.charCodeAt(0),l);_.inside&&m_(p,!0);let v=s_(p[p.length-1].value),y=l_(f.charCodeAt(0),v.charCodeAt(v.length-1),l);y.inside&&m_(p,!1),_.outside&&d!==`
`&&d!==`\r`&&m_(i,!1),y.outside&&(a=f),i.push({value:c,attention:n},...p,{value:c,attention:n},...h),o=h.length>0?`
`:c.charAt(c.length-1)}return i}function a1(e,t,n){let r=new Map;r1(e,r,t,n);let i=(r.size>0?n1(e,r,t,n):void 0)||n1(e,new Map,t,n)||i1(e,new Map,t,n),a=``;for(let e of i)a+=e.value;return a}o1.attention=s1,o1.peek=function(e,t,n){return n.options.emphasis||`*`};function o1(e,t,n,r){let i=n.enter(`phrasing`),a=t1(e,s1,n,n.createTracker(r)),o=a?a1([a],r.before,r.after):``;return i(),o}function s1(e,t){return{construct:`emphasis`,markers:a_(t)===`*`?[`*`,`_`]:[`_`,`*`],sizes:[1]}}function c1(e,t){let n=!1;return md(e,function(e){if(`value`in e&&/\r?\n|\r/.test(e.value)||e.type===`break`)return n=!0,!1}),!!((!e.depth||e.depth<3)&&ai(e)&&(t.options.setext||n))}l1.peek=function(){return`<`};function l1(e){return e.value||``}u1.peek=function(){return`!`};function u1(e,t,n,r){let i=i_(n),a=i===`"`?`Quote`:`Apostrophe`,o=n.enter(`image`),s=n.enter(`label`),c=n.createTracker(r),l=c.move(`![`);return l+=c.move(n.safe(e.alt,{before:l,after:`]`,...c.current()})),l+=c.move(`](`),s(),!e.url&&e.title||/^<|[\0- \u007F]/.test(e.url)?(s=n.enter(`destinationLiteral`),l+=c.move(`<`),l+=c.move(n.safe(e.url,{before:l,after:`>`,...c.current()})),l+=c.move(`>`)):(s=n.enter(`destinationRaw`),l+=c.move(n.safe(e.url,{before:l,after:e.title?` `:`)`,...c.current()}))),s(),e.title&&(s=n.enter(`title${a}`),l+=c.move(` `+i),l+=c.move(n.safe(e.title,{before:l,after:i,...c.current()})),l+=c.move(i),s()),l+=c.move(`)`),o(),l}d1.peek=function(){return`!`};function d1(e,t,n,r){let i=e.referenceType,a=n.enter(`imageReference`),o=n.enter(`label`),s=n.createTracker(r),c=s.move(`![`),l=n.safe(e.alt,{before:c,after:`]`,...s.current()});c+=s.move(l+`][`),o();let u=n.stack;n.stack=u.filter(function(e){return e!==`phrasing`}),o=n.enter(`reference`);let d=n.safe(n.associationId(e),{before:c,after:`]`,...s.current()});return o(),n.stack=u,a(),i===`full`||!l||l!==d?c+=s.move(d+`]`):i===`shortcut`?c=c.slice(0,-1):c+=s.move(`]`),c}f1.peek=function(){return"`"};function f1(e,t,n){let r=e.value||``,i="`",a=-1;for(;RegExp("(^|[^`])"+i+"([^`]|$)").test(r);)i+="`";for(/[^\n\r ]/.test(r)&&(/^[\n\r ]/.test(r)&&/[\n\r ]$/.test(r)||/^`|`$/.test(r))&&(r=` `+r+` `);++a<n.unsafe.length;){let e=n.unsafe[a],t=n.compilePattern(e),i;if(e.atBreak)for(;i=t.exec(r);){let e=i.index;r.charCodeAt(e)===10&&r.charCodeAt(e-1)===13&&e--,r=r.slice(0,e)+` `+r.slice(i.index+1)}}return i+r+i}function p1(e,t){let n=ai(e);return!(t.options.resourceLink||!e.url||e.title||!e.children||e.children.length!==1||e.children[0].type!==`text`||n!==e.url&&`mailto:`+n!==e.url||!/^[a-z][+\-.a-z]+:/i.test(e.url)||/[\0- <>\u007F]/.test(e.url))}m1.peek=function(e,t,n){return p1(e,n)?`<`:`[`};function m1(e,t,n,r){let i=i_(n),a=i===`"`?`Quote`:`Apostrophe`,o=n.createTracker(r);if(p1(e,n)){let t=n.stack;n.stack=t.filter(function(e){return e!==`phrasing`});let r=n.enter(`autolink`),i=o.move(`<`);return i+=o.move(n.containerPhrasing(e,{before:i,after:`>`,...o.current()})),i+=o.move(`>`),r(),n.stack=t,i}let s=n.enter(`link`),c=n.enter(`label`),l=o.move(`[`),u=n.containerPhrasing(e,{before:l,after:`](`,...o.current()});l+=o.move(u),c(),l+=o.move(`](`);let d=/^<|[\0- \u007F]/.test(e.url),f=r.before.charAt(r.before.length-1),p=e.title||void 0;if(!p&&!d&&(f===`
`||f===`\r`)){let e=0;for(;e<u.length&&u.charCodeAt(e)!==93;)e+=u.charCodeAt(e)===92?2:1;u.charCodeAt(e+1)===58&&(p=``)}return!e.url&&typeof p==`string`||d?(c=n.enter(`destinationLiteral`),l+=o.move(`<`),l+=o.move(n.safe(e.url,{before:l,after:`>`,...o.current()})),l+=o.move(`>`)):(c=n.enter(`destinationRaw`),l+=o.move(n.safe(e.url,{before:l,after:typeof p==`string`?` `:`)`,...o.current()}))),c(),typeof p==`string`&&(c=n.enter(`title${a}`),l+=o.move(` `+i),l+=o.move(n.safe(p,{before:l,after:i,...o.current()})),l+=o.move(i),c()),l+=o.move(`)`),s(),l}h1.peek=function(){return`[`};function h1(e,t,n,r){let i=e.referenceType,a=n.enter(`linkReference`),o=n.enter(`label`),s=n.createTracker(r),c=s.move(`[`),l=n.containerPhrasing(e,{before:c,after:`]`,...s.current()});c+=s.move(l+`][`),o();let u=n.stack;n.stack=u.filter(function(e){return e!==`phrasing`}),o=n.enter(`reference`);let d=n.safe(n.associationId(e),{before:c,after:`]`,...s.current()});return o(),n.stack=u,a(),i===`full`||!l||l!==d?c+=s.move(d+`]`):i===`shortcut`?c=c.slice(0,-1):c+=s.move(`]`),c}function g1(e){let t=e.options.bullet||`*`;if(t!==`*`&&t!==`+`&&t!==`-`)throw Error("Cannot serialize items with `"+t+"` for `options.bullet`, expected `*`, `+`, or `-`");return t}function _1(e){let t=g1(e),n=e.options.bulletOther;if(!n)return t===`*`?`-`:`*`;if(n!==`*`&&n!==`+`&&n!==`-`)throw Error("Cannot serialize items with `"+n+"` for `options.bulletOther`, expected `*`, `+`, or `-`");if(n===t)throw Error("Expected `bullet` (`"+t+"`) and `bulletOther` (`"+n+"`) to be different");return n}function e0(e){let t=e.options.bulletOrdered||`.`;if(t!==`.`&&t!==`)`)throw Error("Cannot serialize items with `"+t+"` for `options.bulletOrdered`, expected `.` or `)`");return t}function t0(e){let t=e.options.rule||`*`;if(t!==`*`&&t!==`-`&&t!==`_`)throw Error("Cannot serialize rules with `"+t+"` for `options.rule`, expected `*`, `-`, or `_`");return t}function n0(e){let t=e.options.listItemIndent||`one`;if(t!==`tab`&&t!==`one`&&t!==`mixed`)throw Error("Cannot serialize items with `"+t+"` for `options.listItemIndent`, expected `tab`, `one`, or `mixed`");return t}function r0(e){let t=e.options.strong||`*`;if(t!==`*`&&t!==`_`)throw Error("Cannot serialize strong with `"+t+"` for `options.strong`, expected `*`, or `_`");return t}i0.attention=a0,i0.peek=function(e,t,n){return n.options.strong||`*`};function i0(e,t,n,r){let i=n.enter(`phrasing`),a=t1(e,a0,n,n.createTracker(r)),o=a?a1([a],r.before,r.after):``;return i(),o}function a0(e,t){return{construct:`strong`,markers:r0(t)===`*`?[`*`,`_`]:[`_`,`*`],sizes:[2]}}function o0(e){let t=e.options.ruleRepetition||3;if(t<3)throw Error("Cannot serialize rules with repetition `"+t+"` for `options.ruleRepetition`, expected `3` or more");return t}var s0={blockquote:function(e,t,n,r){let i=n.enter(`blockquote`),a=n.createTracker(r);a.move(`> `),a.shift(2);let o=n.indentLines(n.containerFlow(e,a.current()),hg);return i(),o},break:e_,code:function(e,t,n,r){let i=n_(n),a=e.value||``;if(function(e,t){return!(t.options.fences!==!1||!e.value||e.lang||!/[^\n\r ]/.test(e.value)||/^[\t ]*(?:[\n\r]|$)|(?:^|[\n\r])[\t ]*$/.test(e.value))}(e,n)){let e=n.enter(`codeIndented`),t=n.indentLines(a,r_);return e(),t}let o=n.createTracker(r),s=i.repeat(Math.max(t_(a,i)+1,3)),c=n.enter(`codeFenced`),l=i==="`"?`GraveAccent`:`Tilde`,u=o.move(s);if(e.lang){let t=n.enter(`codeFencedLang${l}`);u+=o.move(n.safe(e.lang,{before:u,after:` `,encode:["`"],...o.current()})),t()}if(e.lang&&e.meta){let t=n.enter(`codeFencedMeta${l}`);u+=o.move(` `),u+=o.move(n.safe(e.meta,{before:u,after:`
`,encode:["`"],...o.current()})),t()}return u+=o.move(`
`),a&&(u+=o.move(a+`
`)),u+=o.move(s),c(),u},definition:function(e,t,n,r){let i=i_(n),a=i===`"`?`Quote`:`Apostrophe`,o=n.enter(`definition`),s=n.enter(`label`),c=n.createTracker(r),l=c.move(`[`);return l+=c.move(n.safe(n.associationId(e),{before:l,after:`]`,...c.current()})),l+=c.move(`]: `),s(),!e.url||/^<|[\0- \u007F]/.test(e.url)?(s=n.enter(`destinationLiteral`),l+=c.move(`<`),l+=c.move(n.safe(e.url,{before:l,after:`>`,...c.current()})),l+=c.move(`>`)):(s=n.enter(`destinationRaw`),l+=c.move(n.safe(e.url,{before:l,after:e.title?` `:`
`,...c.current()}))),s(),e.title&&(s=n.enter(`title${a}`),l+=c.move(` `+i),l+=c.move(n.safe(e.title,{before:l,after:i,...c.current()})),l+=c.move(i),s()),o(),l},emphasis:o1,hardBreak:e_,heading:function(e,t,n,r){let i=Math.max(Math.min(6,e.depth||1),1),a=n.createTracker(r);if(c1(e,n)){let t=n.enter(`headingSetext`),r=n.enter(`phrasing`),o=n.containerPhrasing(e,{...a.current(),before:`
`,after:`
`});return r(),t(),o+`
`+(i===1?`=`:`-`).repeat(o.length-(Math.max(o.lastIndexOf(`\r`),o.lastIndexOf(`
`))+1))}let o=`#`.repeat(i),s=n.enter(`headingAtx`),c=n.enter(`phrasing`);a.move(o+` `);let l=n.containerPhrasing(e,{before:`# `,after:`
`,...a.current()}),u=l.charCodeAt(0);return(u===9||u===32)&&(l=c_(u)+l.slice(1)),l=l?o+` `+l:o,n.options.closeAtx&&(l+=` `+o),c(),s(),l},html:l1,image:u1,imageReference:d1,inlineCode:f1,link:m1,linkReference:h1,list:function(e,t,n,r){let i=n.enter(`list`),a=n.bulletCurrent,o=e.ordered?e0(n):g1(n),s=e.ordered?o===`.`?`)`:`.`:_1(n),c=t&&n.bulletLastUsed?o===n.bulletLastUsed:!1;if(!e.ordered){let t=e.children?e.children[0]:void 0;if(o!==`*`&&o!==`-`||!t||t.children&&t.children[0]||n.stack[n.stack.length-1]!==`list`||n.stack[n.stack.length-2]!==`listItem`||n.stack[n.stack.length-3]!==`list`||n.stack[n.stack.length-4]!==`listItem`||n.indexStack[n.indexStack.length-1]!==0||n.indexStack[n.indexStack.length-2]!==0||n.indexStack[n.indexStack.length-3]!==0||(c=!0),t0(n)===o&&t){let t=-1;for(;++t<e.children.length;){let n=e.children[t];if(n&&n.type===`listItem`&&n.children&&n.children[0]&&n.children[0].type===`thematicBreak`){c=!0;break}}}}c&&(o=s),n.bulletCurrent=o;let l=n.containerFlow(e,r);return n.bulletLastUsed=o,n.bulletCurrent=a,i(),l},listItem:function(e,t,n,r){let i=n0(n),a=n.bulletCurrent||g1(n);t&&t.type===`list`&&t.ordered&&(a=(typeof t.start==`number`&&t.start>-1?t.start:1)+(n.options.incrementListMarker===!1?0:t.children.indexOf(e))+a);let o=a.length+1;(i===`tab`||i===`mixed`&&(t&&t.type===`list`&&t.spread||e.spread))&&(o=Math.ceil(o/4)*4);let s=n.createTracker(r);s.move(a+` `.repeat(o-a.length)),s.shift(o);let c=n.enter(`listItem`),l=n.indentLines(n.containerFlow(e,s.current()),function(e,t,n){return t?(n?``:` `.repeat(o))+e:(n?a:a+` `.repeat(o-a.length))+e});return c(),l},paragraph:function(e,t,n,r){let i=n.enter(`paragraph`),a=n.enter(`phrasing`),o=n.containerPhrasing(e,r);return a(),i(),o},root:function(e,t,n,r){if(!e.children.some(function(e){return mg(e)}))return n.containerFlow(e,r);let i=n.enter(`phrasing`),a=n.containerPhrasing(e,r);return i(),a},strong:i0,text:function(e,t,n,r){let i=t?t.children:[],a=n.indexStack[n.indexStack.length-1];return n.safe(e.value,{...r,afterNode:i[a+1],beforeNode:i[a-1]})},thematicBreak:function(e,t,n){let r=(t0(n)+(n.options.ruleSpaces?` `:``)).repeat(o0(n));return n.options.ruleSpaces?r.slice(0,-1):r}};function c0(e){let t=e._align;this.enter({type:`table`,align:t.map(function(e){return e===`none`?null:e}),children:[],position:void 0},e),this.data.inTable=!0}function l0(e){this.exit(e),this.data.inTable=void 0}function u0(e){this.enter({type:`tableRow`,children:[],position:void 0},e)}function d0(e){this.exit(e)}function f0(e){this.enter({type:`tableCell`,children:[],position:void 0},e)}function p0(e){let t=this.resume();this.data.inTable&&(t=t.replace(/\\([\\|])/g,m0));let n=this.stack[this.stack.length-1];n.type,n.value=t,this.exit(e)}function m0(e,t){return t===`|`?t:e}function h0(e){let{tableCellPadding:t,tablePipeAlign:n,stringLength:r}=e||{},i=t?` `:`|`;return{handlers:{inlineCode:function(e,t,n){let r=s0.inlineCode(e,t,n);if(!n.stack.includes(`tableCell`))return r;let i=[],a=0,o=r.indexOf(`|`);for(;o!==-1;){let e=o;for(;e>a&&r.charCodeAt(e-1)===92;)e--;i.push(r.slice(a,o)),(o-e)%2==0&&i.push(`\\`),a=o,o=r.indexOf(`|`,o+1)}return i.push(r.slice(a)),i.join(``)},table:function(e,t,n,r){let i=s(e,n,r),a=i[0];if(a){let t=e.align?e.align.length:0,n=-1;if(!t)for(;++n<i.length;)i[n].length>t&&(t=i[n].length);for(;a.length<t;)a.push(``)}return o(i,e.align)},tableCell:a,tableRow:function(e,t,n,r){let i=o([c(e,n,r)]);return i.slice(0,i.indexOf(`
`))}},join:[g0],unsafe:[{character:`\r`,inConstruct:`tableCell`},{character:`
`,inConstruct:`tableCell`},{atBreak:!0,character:`|`,after:`[	 :-]`},{character:`|`,inConstruct:`tableCell`},{atBreak:!0,character:`:`,after:`-`},{atBreak:!0,character:`-`,after:`[:|-]`}]};function a(e,t,n,r){let a=n.enter(`tableCell`),o=n.enter(`phrasing`),s=n.containerPhrasing(e,{...r,before:i,after:i});return o(),a(),s}function o(e,i){return dg(e,{align:i,alignDelimiters:n,fillRows:!1,padding:t,stringLength:r})}function s(e,t,n){let{children:r}=e,i=-1,a=[],o=t.enter(`table`);for(;++i<r.length;)a[i]=c(r[i],t,n);return o(),a}function c(e,t,n){let{children:r}=e,i=-1,o=[],s=t.enter(`tableRow`);for(;++i<r.length;)o[i]=a(r[i],e,t,n);return s(),o}}function g0(e,t,n,r){if(e.type===`table`&&n.type===`listItem`&&n.spread===!1&&(t.type===`definition`||t.type===`heading`&&_0(t,r)||t.type===`paragraph`||t.type===`table`))return 1}function _0(e,t){let n=!1;return md(e,function(e){if(e.type===`break`||`value`in e&&/\r?\n|\r/.test(e.value))return n=!0,!1}),!!((!e.depth||e.depth<3)&&ai(e)&&(t.options.setext||n))}function ev(e){let t=this.stack[this.stack.length-2];t.type,t.checked=e.type===`taskListCheckValueChecked`}function tv(e){let t=this.stack[this.stack.length-2];if(t&&t.type===`listItem`&&typeof t.checked==`boolean`){let e=this.stack[this.stack.length-1];e.type;let n=e.children[0];if(n&&n.type===`text`){let r=t.children,i=-1,a;for(;++i<r.length;){let e=r[i];if(e.type===`paragraph`){a=e;break}}a===e&&(n.value=n.value.slice(1),n.value.length===0?e.children.shift():e.position&&n.position&&typeof n.position.start.offset==`number`&&(n.position.start.column++,n.position.start.offset++,e.position.start={...n.position.start}))}}this.exit(e)}function nv(e,t,n,r){if(!t||t.type!==`listItem`||iv(t)!==e)return s0.paragraph(e,t,n,r);let i=`[`+(t.checked?`x`:` `)+`] `,a=n.createTracker(r);return a.move(i),i+s0.paragraph(e.children.length>0?e:{type:`paragraph`,children:[{type:`text`,value:` `}]},t,n,{...r,...a.current()})}function rv(e,t,n){if(e.type!==`definition`||n.type!==`listItem`)return;let r=iv(n);if(r&&n.children.indexOf(e)<n.children.indexOf(r))return 0}function iv(e){if(typeof e.checked==`boolean`)for(let t of e.children){if(t.type===`paragraph`)return t;if(t.type!==`definition`)return}}function av(){return[{transforms:[ah],enter:{literalAutolink:_m,literalAutolinkEmail:eh,literalAutolinkHttp:eh,literalAutolinkWww:eh},exit:{literalAutolink:ih,literalAutolinkEmail:rh,literalAutolinkHttp:th,literalAutolinkWww:nh}},{enter:{gfmFootnoteCallString:fh,gfmFootnoteCall:ph,gfmFootnoteDefinitionLabelString:mh,gfmFootnoteDefinition:hh},exit:{gfmFootnoteCallString:gh,gfmFootnoteCall:_h,gfmFootnoteDefinitionLabelString:eg,gfmFootnoteDefinition:tg}},{canContainEols:[`delete`],enter:{strikethrough:sg},exit:{strikethrough:cg}},{enter:{table:c0,tableData:f0,tableHeader:f0,tableRow:u0},exit:{codeText:p0,table:l0,tableData:d0,tableHeader:d0,tableRow:d0}},{exit:{taskListCheckValueChecked:ev,taskListCheckValueUnchecked:ev,paragraph:tv}}]}function ov(e){return{extensions:[{unsafe:[{character:`@`,before:`[+\\-.\\w]`,after:`[\\-.\\w]`,inConstruct:hm,notInConstruct:gm},{character:`.`,before:`[Ww]{3}`,inConstruct:hm,notInConstruct:gm},{character:`:`,before:`[PSps]`,after:`\\/`,inConstruct:hm,notInConstruct:gm}]},rg(e),{handlers:{delete:lg},unsafe:[{character:`~`,inConstruct:`phrasing`,notInConstruct:og}]},h0(e),{handlers:{paragraph:nv},join:[rv]}]}}for(var sv={tokenize:function(e,t,n){let r=0;return i;function i(t){return(t===87||t===119)&&r<3?(r++,e.consume(t),i):t===46&&r===3?(e.consume(t),a):n(t)}function a(e){return e===null?n(e):t(e)}},partial:!0},cv={tokenize:function(e,t,n){let r,i,a;return o;function o(t){return t===46||t===95?e.check(uv,c,s)(t):t===null||B(t)||ra(t)||t!==45&&na(t)?c(t):(a=!0,e.consume(t),o)}function s(t){return t===95?r=!0:(i=r,r=void 0),e.consume(t),o}function c(e){return i||r||!a?n(e):t(e)}},partial:!0},lv={tokenize:function(e,t){let n=0,r=0;return i;function i(o){return o===40?(n++,e.consume(o),i):o===41&&r<n?a(o):o===33||o===34||o===38||o===39||o===41||o===42||o===44||o===46||o===58||o===59||o===60||o===63||o===93||o===95||o===126?e.check(uv,t,a)(o):o===null||B(o)||ra(o)?t(o):(e.consume(o),i)}function a(t){return t===41&&r++,e.consume(t),i}},partial:!0},uv={tokenize:function(e,t,n){return r;function r(o){return o===33||o===34||o===39||o===41||o===42||o===44||o===46||o===58||o===59||o===63||o===95||o===126?(e.consume(o),r):o===38?(e.consume(o),a):o===93?(e.consume(o),i):o===60||o===null||B(o)||ra(o)?t(o):n(o)}function i(e){return e===null||e===40||e===91||B(e)||ra(e)?t(e):r(e)}function a(e){return L(e)?o(e):n(e)}function o(t){return t===59?(e.consume(t),r):L(t)?(e.consume(t),o):n(t)}},partial:!0},dv={tokenize:function(e,t,n){return function(t){return e.consume(t),r};function r(e){return R(e)?n(e):t(e)}},partial:!0},fv={name:`wwwAutolink`,tokenize:function(e,t,n){let r=this;return function(t){return t!==87&&t!==119||!hv.call(r,r.previous)||ty(r.events)?n(t):(e.enter(`literalAutolink`),e.enter(`literalAutolinkWww`),e.check(sv,e.attempt(cv,e.attempt(lv,i),n),n)(t))};function i(n){return e.exit(`literalAutolinkWww`),e.exit(`literalAutolink`),t(n)}},previous:hv},pv={name:`protocolAutolink`,tokenize:function(e,t,n){let r=this,i=``,a=!1;return function(t){return(t===72||t===104)&&gv.call(r,r.previous)&&!ty(r.events)?(e.enter(`literalAutolink`),e.enter(`literalAutolinkHttp`),i+=String.fromCodePoint(t),e.consume(t),o):n(t)};function o(t){if(L(t)&&i.length<5)return i+=String.fromCodePoint(t),e.consume(t),o;if(t===58){let n=i.toLowerCase();if(n===`http`||n===`https`)return e.consume(t),s}return n(t)}function s(t){return t===47?(e.consume(t),a?c:(a=!0,s)):n(t)}function c(t){return t===null||gi(t)||B(t)||ra(t)||na(t)?n(t):e.attempt(cv,e.attempt(lv,l),n)(t)}function l(n){return e.exit(`literalAutolinkHttp`),e.exit(`literalAutolink`),t(n)}},previous:gv},J={name:`emailAutolink`,tokenize:function(e,t,n){let r=this,i,a;return function(t){return!ey(t)||!_v.call(r,r.previous)||ty(r.events)?n(t):(e.enter(`literalAutolink`),e.enter(`literalAutolinkEmail`),o(t))};function o(t){return ey(t)?(e.consume(t),o):t===64?(e.consume(t),s):n(t)}function s(t){return t===46?e.check(dv,l,c)(t):t===45||t===95||R(t)?(a=!0,e.consume(t),s):l(t)}function c(t){return e.consume(t),i=!0,s}function l(o){return a&&i&&L(r.previous)?(e.exit(`literalAutolinkEmail`),e.exit(`literalAutolink`),t(o)):n(o)}},previous:_v},Y={},mv=48;mv<123;)Y[mv]=J,++mv===58?mv=65:mv===91&&(mv=97);Y[43]=J,Y[45]=J,Y[46]=J,Y[95]=J,Y[72]=[J,pv],Y[104]=[J,pv],Y[87]=[J,fv],Y[119]=[J,fv];function hv(e){return e===null||e===40||e===42||e===95||e===91||e===93||e===126||B(e)}function gv(e){return!L(e)}function _v(e){return!(e===47||ey(e))}function ey(e){return e===43||e===45||e===46||e===95||R(e)}function ty(e){let t=e.length,n=!1;for(;t--;){let r=e[t][1];if((r.type===`labelLink`||r.type===`labelImage`)&&!r._balanced){n=!0;break}if(r._gfmAutolinkLiteralWalkedInto){n=!1;break}}return e.length>0&&!n&&(e[e.length-1][1]._gfmAutolinkLiteralWalkedInto=!0),n}var ny={tokenize:function(e,t,n){let r=this;return U(e,function(e){let i=r.events[r.events.length-1];return i&&i[1].type===`gfmFootnoteDefinitionIndent`&&i[2].sliceSerialize(i[1],!0).length===4?t(e):n(e)},`gfmFootnoteDefinitionIndent`,5)},partial:!0};function ry(e,t,n){let r=this,i=r.events.length,a=r.parser.gfmFootnotes||(r.parser.gfmFootnotes=[]),o;for(;i--;){let e=r.events[i][1];if(e.type===`labelImage`){o=e;break}if(e.type===`gfmFootnoteCall`||e.type===`labelLink`||e.type===`label`||e.type===`image`||e.type===`link`)break}return function(i){if(!o||!o._balanced)return n(i);let s=I(r.sliceSerialize({start:o.end,end:r.now()}));return s.codePointAt(0)!==94||!a.includes(s.slice(1))?n(i):(e.enter(`gfmFootnoteCallLabelMarker`),e.consume(i),e.exit(`gfmFootnoteCallLabelMarker`),t(i))}}function iy(e,t){let n=e.length;for(;n--;)if(e[n][1].type===`labelImage`&&e[n][0]===`enter`){e[n][1];break}e[n+1][1].type=`data`,e[n+3][1].type=`gfmFootnoteCallLabelMarker`;let r={type:`gfmFootnoteCall`,start:Object.assign({},e[n+3][1].start),end:Object.assign({},e[e.length-1][1].end)},i={type:`gfmFootnoteCallMarker`,start:Object.assign({},e[n+3][1].end),end:Object.assign({},e[n+3][1].end)};i.end.column++,i.end.offset++,i.end._bufferIndex++;let a={type:`gfmFootnoteCallString`,start:Object.assign({},i.end),end:Object.assign({},e[e.length-1][1].start)},o={type:`chunkString`,contentType:`string`,start:Object.assign({},a.start),end:Object.assign({},a.end)},s=[e[n+1],e[n+2],[`enter`,r,t],e[n+3],e[n+4],[`enter`,i,t],[`exit`,i,t],[`enter`,a,t],[`enter`,o,t],[`exit`,o,t],[`exit`,a,t],e[e.length-2],e[e.length-1],[`exit`,r,t]];return e.splice(n,e.length-n+1,...s),e}function ay(e,t,n){let r=this,i=r.parser.gfmFootnotes||(r.parser.gfmFootnotes=[]),a=0,o;return function(t){return e.enter(`gfmFootnoteCall`),e.enter(`gfmFootnoteCallLabelMarker`),e.consume(t),e.exit(`gfmFootnoteCallLabelMarker`),s};function s(t){return t===94?(e.enter(`gfmFootnoteCallMarker`),e.consume(t),e.exit(`gfmFootnoteCallMarker`),e.enter(`gfmFootnoteCallString`),e.enter(`chunkString`).contentType=`string`,c):n(t)}function c(s){if(a>999||s===93&&!o||s===null||s===91||B(s))return n(s);if(s===93){e.exit(`chunkString`);let a=e.exit(`gfmFootnoteCallString`);return i.includes(I(r.sliceSerialize(a)))?(e.enter(`gfmFootnoteCallLabelMarker`),e.consume(s),e.exit(`gfmFootnoteCallLabelMarker`),e.exit(`gfmFootnoteCall`),t):n(s)}return B(s)||(o=!0),a++,e.consume(s),s===92?l:c}function l(t){return t===91||t===92||t===93?(e.consume(t),a++,c):c(t)}}function oy(e,t,n){let r=this,i=r.parser.gfmFootnotes||(r.parser.gfmFootnotes=[]),a,o=0,s;return function(t){return e.enter(`gfmFootnoteDefinition`)._container=!0,e.enter(`gfmFootnoteDefinitionLabel`),e.enter(`gfmFootnoteDefinitionLabelMarker`),e.consume(t),e.exit(`gfmFootnoteDefinitionLabelMarker`),c};function c(t){return t===94?(e.enter(`gfmFootnoteDefinitionMarker`),e.consume(t),e.exit(`gfmFootnoteDefinitionMarker`),e.enter(`gfmFootnoteDefinitionLabelString`),e.enter(`chunkString`).contentType=`string`,l):n(t)}function l(t){if(o>999||t===93&&!s||t===null||t===91||B(t))return n(t);if(t===93){e.exit(`chunkString`);let n=e.exit(`gfmFootnoteDefinitionLabelString`);return a=I(r.sliceSerialize(n)),e.enter(`gfmFootnoteDefinitionLabelMarker`),e.consume(t),e.exit(`gfmFootnoteDefinitionLabelMarker`),e.exit(`gfmFootnoteDefinitionLabel`),d}return B(t)||(s=!0),o++,e.consume(t),t===92?u:l}function u(t){return t===91||t===92||t===93?(e.consume(t),o++,l):l(t)}function d(t){return t===58?(e.enter(`definitionMarker`),e.consume(t),e.exit(`definitionMarker`),i.includes(a)||i.push(a),U(e,f,`gfmFootnoteDefinitionWhitespace`)):n(t)}function f(e){return t(e)}}function sy(e,t,n){return e.check(ha,t,e.attempt(ny,t,n))}function cy(e){e.exit(`gfmFootnoteDefinition`)}function ly(e){let t=(e||{}).singleTilde,n={name:`strikethrough`,tokenize:function(e,n,r){let i=this.previous,a=this.events,o=0;return function(t){return i===126&&a[a.length-1][1].type!==`characterEscape`?r(t):(e.enter(`strikethroughSequenceTemporary`),s(t))};function s(a){let c=W(i);if(a===126)return o>1?r(a):(e.consume(a),o++,s);if(o<2&&!t)return r(a);let l=e.exit(`strikethroughSequenceTemporary`),u=W(a);return l._open=!u||u===2&&!!c,l._close=!c||c===2&&!!u,n(a)}},resolveAll:function(e,t){let n=-1;for(;++n<e.length;)if(e[n][0]===`enter`&&e[n][1].type===`strikethroughSequenceTemporary`&&e[n][1]._close){let r=n;for(;r--;)if(e[r][0]===`exit`&&e[r][1].type===`strikethroughSequenceTemporary`&&e[r][1]._open&&e[n][1].end.offset-e[n][1].start.offset===e[r][1].end.offset-e[r][1].start.offset){e[n][1].type=`strikethroughSequence`,e[r][1].type=`strikethroughSequence`;let i={type:`strikethrough`,start:Object.assign({},e[r][1].start),end:Object.assign({},e[n][1].end)},a={type:`strikethroughText`,start:Object.assign({},e[r][1].end),end:Object.assign({},e[n][1].start)},o=[[`enter`,i,t],[`enter`,e[r][1],t],[`exit`,e[r][1],t],[`enter`,a,t]],s=t.parser.constructs.insideSpan.null;s&&P(o,o.length,0,da(s,e.slice(r+1,n),t)),P(o,o.length,0,[[`exit`,a,t],[`enter`,e[n][1],t],[`exit`,e[n][1],t],[`exit`,i,t]]),P(e,r-1,n-r+3,o),n=r+o.length-2;break}}for(n=-1;++n<e.length;)e[n][1].type===`strikethroughSequenceTemporary`&&(e[n][1].type=`data`);return e}};return t??=!0,{text:{126:n},insideSpan:{null:[n]},attentionMarkers:{null:[126]}}}var uy=class{constructor(){this.map=[],this.index=new Map}add(e,t,n){dy(this,e,t,n)}consume(e){if(this.map.sort(function(e,t){return e[0]-t[0]}),this.map.length===0)return;let t=this.map.length,n=[];for(;t>0;)--t,n.push(e.slice(this.map[t][0]+this.map[t][1]),this.map[t][2]),e.length=this.map[t][0];n.push(e.slice()),e.length=0;let r=n.pop();for(;r;){for(let t of r)e.push(t);r=n.pop()}this.map.length=0,this.index.clear()}};function dy(e,t,n,r){if(n===0&&r.length===0)return;let i=e.index.get(t);if(i){i[1]+=n,i[2].push(...r);return}let a=[t,n,r];e.map.push(a),e.index.set(t,a)}function fy(e,t){let n=!1,r=[];for(;t<e.length;){let i=e[t];if(n){if(i[0]===`enter`)i[1].type===`tableContent`&&r.push(e[t+1][1].type===`tableDelimiterMarker`?`left`:`none`);else if(i[1].type===`tableContent`){if(e[t-1][1].type===`tableDelimiterMarker`){let e=r.length-1;r[e]=r[e]===`left`?`center`:`right`}}else if(i[1].type===`tableDelimiterRow`)break}else i[0]===`enter`&&i[1].type===`tableDelimiterRow`&&(n=!0);t+=1}return r}function py(e,t,n){let r=this,i=0,a=0,o;return function(e){let t=r.events.length-1;for(;t>-1;){let{type:e}=r.events[t][1];if(e===`lineEnding`||e===`linePrefix`)t--;else break}let i=t>-1?r.events[t][1].type:null,a=i===`tableHead`||i===`tableRow`?b:s;return a===b&&r.parser.lazy[r.now().line]?n(e):a(e)};function s(t){return e.enter(`tableHead`),e.enter(`tableRow`),t===124||(o=!0,a+=1),c(t)}function c(t){return t===null?n(t):z(t)?a>1?(a=0,r.interrupt=!0,e.exit(`tableRow`),e.enter(`lineEnding`),e.consume(t),e.exit(`lineEnding`),d):n(t):V(t)?U(e,c,`whitespace`)(t):(a+=1,o&&(o=!1,i+=1),t===124?(e.enter(`tableCellDivider`),e.consume(t),e.exit(`tableCellDivider`),o=!0,c):(e.enter(`data`),l(t)))}function l(t){return t===null||t===124||B(t)?(e.exit(`data`),c(t)):(e.consume(t),t===92?u:l)}function u(t){return t===92||t===124?(e.consume(t),l):l(t)}function d(t){return r.interrupt=!1,r.parser.lazy[r.now().line]?n(t):(e.enter(`tableDelimiterRow`),o=!1,V(t)?U(e,f,`linePrefix`,r.parser.constructs.disable.null.includes(`codeIndented`)?void 0:4)(t):f(t))}function f(t){return t===45||t===58?m(t):t===124?(o=!0,e.enter(`tableCellDivider`),e.consume(t),e.exit(`tableCellDivider`),p):y(t)}function p(t){return V(t)?U(e,m,`whitespace`)(t):m(t)}function m(t){return t===58?(a+=1,o=!0,e.enter(`tableDelimiterMarker`),e.consume(t),e.exit(`tableDelimiterMarker`),h):t===45?(a+=1,h(t)):t===null||z(t)?v(t):y(t)}function h(t){return t===45?(e.enter(`tableDelimiterFiller`),g(t)):y(t)}function g(t){return t===45?(e.consume(t),g):t===58?(o=!0,e.exit(`tableDelimiterFiller`),e.enter(`tableDelimiterMarker`),e.consume(t),e.exit(`tableDelimiterMarker`),_):(e.exit(`tableDelimiterFiller`),_(t))}function _(t){return V(t)?U(e,v,`whitespace`)(t):v(t)}function v(n){return n===124?f(n):n===null||z(n)?!o||i!==a?y(n):(e.exit(`tableDelimiterRow`),e.exit(`tableHead`),t(n)):y(n)}function y(e){return n(e)}function b(t){return e.enter(`tableRow`),x(t)}function x(n){return n===124?(e.enter(`tableCellDivider`),e.consume(n),e.exit(`tableCellDivider`),x):n===null||z(n)?(e.exit(`tableRow`),t(n)):V(n)?U(e,x,`whitespace`)(n):(e.enter(`data`),S(n))}function S(t){return t===null||t===124||B(t)?(e.exit(`data`),x(t)):(e.consume(t),t===92?ee:S)}function ee(t){return t===92||t===124?(e.consume(t),S):S(t)}}function my(e,t){let n=-1,r=!0,i=0,a=[0,0,0,0],o=[0,0,0,0],s=!1,c=0,l,u,d,f=new uy;for(;++n<e.length;){let p=e[n],m=p[1];p[0]===`enter`?m.type===`tableHead`?(s=!1,c!==0&&(gy(f,t,c,l,u),u=void 0,c=0),l={type:`table`,start:Object.assign({},m.start),end:Object.assign({},m.end)},f.add(n,0,[[`enter`,l,t]])):m.type===`tableRow`||m.type===`tableDelimiterRow`?(r=!0,d=void 0,a=[0,0,0,0],o=[0,n+1,0,0],s&&(s=!1,u={type:`tableBody`,start:Object.assign({},m.start),end:Object.assign({},m.end)},f.add(n,0,[[`enter`,u,t]])),i=m.type===`tableDelimiterRow`?2:u?3:1):i&&(m.type===`data`||m.type===`tableDelimiterMarker`||m.type===`tableDelimiterFiller`)?(r=!1,o[2]===0&&(a[1]!==0&&(o[0]=o[1],d=hy(f,t,a,i,void 0,d),a=[0,0,0,0]),o[2]=n)):m.type===`tableCellDivider`&&(r?r=!1:(a[1]!==0&&(o[0]=o[1],d=hy(f,t,a,i,void 0,d)),a=o,o=[a[1],n,0,0])):m.type===`tableHead`?(s=!0,c=n):m.type===`tableRow`||m.type===`tableDelimiterRow`?(c=n,a[1]===0?o[1]!==0&&(d=hy(f,t,o,i,n,d)):(o[0]=o[1],d=hy(f,t,a,i,n,d)),i=0):i&&(m.type===`data`||m.type===`tableDelimiterMarker`||m.type===`tableDelimiterFiller`)&&(o[3]=n)}for(c!==0&&gy(f,t,c,l,u),f.consume(t.events),n=-1;++n<t.events.length;){let e=t.events[n];e[0]===`enter`&&e[1].type===`table`&&(e[1]._align=fy(t.events,n))}return e}function hy(e,t,n,r,i,a){let o=r===1?`tableHeader`:r===2?`tableDelimiter`:`tableData`;n[0]!==0&&(a.end=Object.assign({},_y(t.events,n[0])),e.add(n[0],0,[[`exit`,a,t]]));let s=_y(t.events,n[1]);if(a={type:o,start:Object.assign({},s),end:Object.assign({},s)},e.add(n[1],0,[[`enter`,a,t]]),n[2]!==0){let i=_y(t.events,n[2]),a=_y(t.events,n[3]),o={type:`tableContent`,start:Object.assign({},i),end:Object.assign({},a)};if(e.add(n[2],0,[[`enter`,o,t]]),r!==2){let r=t.events[n[2]],i=t.events[n[3]];if(r[1].end=Object.assign({},i[1].end),r[1].type=`chunkText`,r[1].contentType=`text`,n[3]>n[2]+1){let t=n[2]+1,r=n[3]-n[2]-1;e.add(t,r,[])}}e.add(n[3]+1,0,[[`exit`,o,t]])}return i!==void 0&&(a.end=Object.assign({},_y(t.events,i)),e.add(i,0,[[`exit`,a,t]]),a=void 0),a}function gy(e,t,n,r,i){let a=[],o=_y(t.events,n);i&&(i.end=Object.assign({},o),a.push([`exit`,i,t])),r.end=Object.assign({},o),a.push([`exit`,r,t]),e.add(n+1,0,a)}function _y(e,t){let n=e[t],r=n[0]===`enter`?`start`:`end`;return n[1][r]}var e2={name:`tasklistCheck`,tokenize:function(e,t,n){let r=this;return function(t){return r.previous!==null||!r._gfmTasklistFirstContentOfListItem?n(t):(e.enter(`taskListCheck`),e.enter(`taskListCheckMarker`),e.consume(t),e.exit(`taskListCheckMarker`),i)};function i(t){return B(t)?(e.enter(`taskListCheckValueUnchecked`),e.consume(t),e.exit(`taskListCheckValueUnchecked`),a):t===88||t===120?(e.enter(`taskListCheckValueChecked`),e.consume(t),e.exit(`taskListCheckValueChecked`),a):n(t)}function a(t){return t===93?(e.enter(`taskListCheckMarker`),e.consume(t),e.exit(`taskListCheckMarker`),e.exit(`taskListCheck`),o):n(t)}function o(r){return z(r)?t(r):V(r)?e.check({tokenize:t2},t,n)(r):n(r)}}};function t2(e,t,n){return U(e,function(e){return e===null?n(e):t(e)},`whitespace`)}function n2(e){return di([{text:Y},{document:{91:{name:`gfmFootnoteDefinition`,tokenize:oy,continuation:{tokenize:sy},exit:cy}},text:{91:{name:`gfmFootnoteCall`,tokenize:ay},93:{name:`gfmPotentialFootnoteCall`,add:`after`,tokenize:ry,resolveTo:iy}}},ly(e),{flow:{null:{name:`table`,tokenize:py,resolveAll:my}}},{text:{91:e2}}])}var r2={};function i2(e){let t=this,n=e||r2,r=t.data(),i=r.micromarkExtensions||=[],a=r.fromMarkdownExtensions||=[],o=r.toMarkdownExtensions||=[];i.push(n2(n)),a.push(av()),o.push(ov(n))}var X=(e,t,n,r,i=`reference`)=>({slug:e,title:t,path:n,content_markdown:r,status:i}),Z=(e,t,n,r)=>X(e,t,`docs/project/`+n+`.md`,r),Q=[{section:`Introduction`,pages:[Z(`introduction/overview`,`What is VDI?`,`overview`,`# What is VDI?

Verifiable Data Infrastructure (VDI) is an oracle for Aztec. It lets a smart contract use a fact from outside the blockchain, such as a market price, without taking the caller's word for it.

Imagine a lending application. A borrower wants to show that their collateral is worth enough to cover a loan. The application needs two inputs: a market price that many people can use, and a balance that belongs to one person. VDI supplies the price. The application can check the balance against that price in a private call.

## One address, many feeds

[One consumer](multi-feed.md) handles 20 prices, three exchange sessions and two drand beacons. The caller selects one feed per call. The contract looks up that feed’s schema, verifies the signed bytes and decodes the answer. Reading BTC/USD does not advance the ETH/USD round. See the [list of supported feeds](registry.md).

## One quote, many readers

Operators collect observations and sign a statement about a particular feed and time. The caller brings that statement to Aztec. The contract verifies it against keys and rules selected when the contract was deployed. A second borrower can use the same statement while it is current and fresh. Neither borrower needs an operator to sign a personal request.

## What can an application ask?

| Question | Feed example | What the application receives |
| --- | --- | --- |
| How many dollars is one BTC worth? | BTC/USD | An unsigned integer with a fixed decimal scale |
| Is the regular trading session open? | NYSE/MARKET_STATUS | A session state, including an explicit unknown state |
| What did a randomness beacon publish? | DRAND/QUICKNET | The beacon round and 32 bytes of randomness |

The data itself can be public. What can remain private is how the application uses it. A public digest can still identify the quote. See [private execution](privacy.md).

## Where to begin

- **Exploring:** [Follow a quote through Explorer](../explorer.md). No wallet required.
- **Evaluating the design:** read [Why VDI?](why.md), [core concepts](concepts.md) and [architecture](architecture.md).
- **Building:** [try a frozen example](../offline.md), then [connect an Aztec application](../integration.md).
- **Operating:** learn [how the network reaches quorum](../QUORUM.md) before [running a node](../../oracle/typed-v2-runtime.md).

See [project status](status.md).
`),Z(`introduction/why-vdi`,`Why VDI?`,`why`,`# Why VDI?

An HTTP response can tell a browser what a server reported. It cannot, by itself, tell a contract which operators agreed, whether the bytes changed in transit, or whether the quote is still usable.

## From a claim to a checkable statement

Suppose Alice and Bob both submit “BTC is worth 65,000”. The numbers look identical. Alice has a current BTC/USD certificate. Bob has yesterday's certificate, or a quote in a different currency. Comparing only the number misses both differences.

VDI binds the feed, schema, value, network, operator set and time window to a signed header. The consumer compares those fields with its own policy. A correct signature for another network does not make that statement suitable here.

## Why bring the data with the call?

A contract does not need to make a live HTTP request during private execution. Operators can publish a certificate before they know who will use it. A wallet can retrieve the bytes from Explorer or the proposing operator. Changing the delivery service does not require changing the trusted keys.

The trade-off is that the caller must obtain a usable certificate and get the transaction included in time. An endpoint can withhold a newer answer. Passing the freshness check does not prove that no newer answer exists elsewhere.

## When VDI is not enough

A dashboard may only need a read-only HTTP response. A settlement contract needs verification and application-specific limits. A confidential data source needs protection before publication: VDI does not turn a public price feed into encrypted data. See [trust assumptions](trust.md) and [application examples](applications.md).
`),Z(`introduction/core-concepts`,`Core concepts`,`concepts`,`# Core concepts

Read a VDI response as three things: a statement, evidence of who signed it, and a rule for deciding whether to accept it.

## The statement

- **Feed:** a stable question. BTC/USD means USD per BTC, not BTC per USD.
- **Schema:** the rules for reading the answer. At scale 8, the integer 125000000 means 1.25. A scale of 6 would yield 125 instead.
- **Observation:** a measurement and its time. This is not necessarily the time the operator signs.
- **Round:** a numbered scheduling slot. Different feeds can share a round. A drand beacon has its own separate sequence.
- **Manifest:** evidence metadata committed to by the header. It is not a proof that every source was accurate.

## Who agreed?

A **provider** supplies an observation. An **operator** evaluates observations and may sign. The **proposer** is the operator responsible for assembling a certificate for one feed and slot. Three sources at one operator are not three operator signatures.

The **header** is the fixed-size statement. Its **digest** identifies the signed bytes. A **certificate** combines that header with signer positions and signatures. The actual value and manifest travel alongside it.

## Who decides?

A **consumer** is the Aztec contract that enforces a deployment policy. Its **cursor** remembers the most recently accepted round and digest separately for each feed. Explorer's latest indexed round and the consumer's cursor can differ. [Follow the data flow](architecture.md) or [work through a replay example](freshness.md).
`),Z(`introduction/architecture`,`Architecture`,`architecture`,`# Architecture

VDI separates the service that makes a statement from the service that delivers it and the contract that acts on it.

\`\`\`text
Price APIs      Exchange sessions      drand
    │                   │                │
    └───────────┬───────┴────────────────┘
                ▼
      Five operator processes
      Proposer collects 3 signatures
                │
         V2 certificate + CBOR
           ┌────┴─────┐
           ▼          ▼
       Explorer    Operator API
           └────┬─────┘
                ▼
         Wallet + SDK
                ▼
     Aztec private verification
                │
     Public time and round checks
\`\`\`

## Publishing a round

Each operator runs its own data collection. The scheduled proposer builds one header. Peers compare the proposal with their own observations before signing that same header. The proposer stores a completed certificate. Peers need not store a copy of it.

## Delivering a round

Explorer polls across operators, checks certificates and indexes history. This is why one operator can answer 404 while Explorer has the requested round. The SDK prepares the original bytes for the contract. Neither Explorer nor the SDK has the authority to add a signer.

## Using a round

One deployed address serves the [compiled registry](registry.md). The private call looks up the expected feed ID, checks its schema hash and aggregation ID against the signed header, verifies the certificate and decodes the committed bytes. The public check uses the slot selected by that lookup, not an index supplied by the caller. It checks block time and the last round for that feed. If that check fails, the transaction reverts, including the application action that depended on it.

| State | Owner | Why it matters |
| --- | --- | --- |
| Signing decisions | Each operator | Prevent a second vote for a conflicting header |
| Indexed history | Explorer | Find certificates across rotating proposers |
| Accepted round and digest per feed | Aztec consumer | Reject rollback and conflicting reuse |
| Balances, claims and permissions | Application | Decide what a valid observation authorizes |

For source files and package boundaries see the [implementation map](../feed-architecture.md).
`),Z(`introduction/applications`,`Application examples`,`applications`,`# Application examples

These are design examples, not deployed VDI products. In each case the application makes a decision after verification.

## Collateral check

A user deposits 0.25 BTC. At an illustrative 60,000 USD per BTC, the collateral is worth 15,000 USD. A 150% collateral requirement allows at most 10,000 USD in debt.

With BTC amounts in satoshis and both price and debt in USD scaled by 10⁸, compare **2 × satoshis × price ≥ 3 × debt × 10⁸**. Use checked arithmetic wide enough for intermediate products. Rounding a displayed price before the check can change the result at the boundary.

The application must establish ownership of the collateral and define how to handle outages. VDI only supplies the price. [Prepare BTC/USD](../integration.md).

## Trading session gate

A trading application can require NYSE/MARKET_STATUS to equal \`open\`. A verified \`halted\` result means reject the order. A timeout means the application cannot establish the session state. Keep those outcomes distinct so users know whether to wait or investigate.

If the trade also requires a price, verify both feeds separately and bound the difference between their observation times. Equal VDI round numbers alone do not prove simultaneous measurements.

## Public draw

Close entries before a predetermined future drand beacon. Record the chain, target beacon round and participant list before the result is known. Verify the returned beacon round as well as the VDI certificate. Record settlement once in application state.

A caller must not be free to choose among past beacons. Define a timeout policy in advance. Operators verify the upstream BLS signature; the current Aztec consumer does not independently verify BLS. See [feed profiles](../../oracle/FEEDS.md).
`),Z(`introduction/status`,`Project status`,`status`,`# Project status

VDI 0.3.0 uses Attestation V2 for Aztec applications. The version of a software package, the version of a signed statement and the availability of a hosted service are separate facts.

## Implemented in the repository

- V2 typed prices, exchange sessions and drand beacons.
- Five-operator configuration with three signatures per consumer certificate, durable signing decisions and rotating proposers.
- Explorer history, TypeScript preparation, standalone Noir verification and a [single Aztec consumer for 25 feeds](multi-feed.md).

The [test record](../testing.md) distinguishes local execution from proof generation. Neither demonstrates acceptance by a public network.

## Deployment boundaries

Local Compose runs five processes with a one-minute slot. The [Altare profile](../../oracle/ALTARE-set200.md) uses a 15-minute slot on one host. Five keys on the same machine do not provide five independent failure domains. Check the actual deployment before choosing freshness limits or trusting keys.

## Proposed or not established

Automatic replacement of a failed proposer within a slot is a [design proposal](../leader-failover-v1.md). A planned catalog entry is not a signed feed. A reserved signature suite is not an enabled verifier. Public testnet acceptance is not implied by the V2 specification.

For release checks see [migration and testnet](../migration.md). To contribute, [propose a feed](../feed-proposals.md) or read the [contribution guide](../../CONTRIBUTING.md).
`)]},{section:`Get started`,pages:[X(`start`,`Start here`,`docs/start.md`,`# Start here

[Read via PXE Capsules](project/capsules.md) · [One address for all feeds](project/multi-feed.md)

New to the project? Read [What is VDI?](project/overview.md), [why it exists](project/why.md) and [how it works](project/architecture.md).

VDI gives an Aztec application a signed answer to a question such as “How many USD is one BTC worth?” Three of five operators must sign the same V2 header. Explorer shows the result. Your contract checks the signatures and reads the value from the bytes they committed to.

| I want to… | Start with |
| --- | --- |
| Try the SDK without a server | [Run a frozen example](offline.md) |
| Inspect a price without a wallet | [Use Explorer](explorer.md) |
| Fetch BTC/USD and simulate a private call | [Node.js to Aztec](integration.md) |
| Run five operators on one machine | [Local setup](../README.md#run-a-local-quorum) |
| Upgrade an existing application | [V2 migration and testnet checks](migration.md) |

## One contract for 25 feeds

Use one consumer address for prices, market sessions and both drand chains. Select a feed with \`forFeed(policy, "BTC/USD")\`. The contract checks the expected ID and signed schema together, then advances only that feed’s cursor. [Read different types on one instance](project/multi-feed.md).

## Read one certificate

Use a running local stack. For a remote deployment, replace the origin only after checking that the overview returns V2 JSON. No wallet, provider token or signing key is needed to read Explorer.

\`\`\`bash
export VDI=http://127.0.0.1:8080
curl -fsS "$VDI/api/v2/overview"
curl -fsS "$VDI/api/v2/feeds/BTC/USD"
curl -fsS "$VDI/api/v2/attestations/BTC/USD/latest"
\`\`\`

Look for \`feedId\`, \`roundId\`, \`observedAt\` and \`validUntil\`. The response also carries the base64 header, certificate and CBOR artifacts. A feed definition without a certificate means there is nothing to consume yet.

## Which version do I need?

VDI 0.3.0 uses **Attestation V2**, the **0.3.0 TypeScript SDK** and the **Aztec 6.2.0** consumer. A feed can still have schema version 1. That number describes the shape of its value, not the protocol.

Explorer and the SDK are useful for inspection. Neither a green badge nor a preview replaces contract verification. Read the [security limits](SECURITY.md) before using testnet keys.
`,`v`+t),X(`guides/offline`,`Try V2 offline`,`docs/offline.md`,`# Try V2 offline

No provider credentials, wallet, Go toolchain or live server required. Use Node ≥24.15 and npm from the repository root. After installing dependencies the example runs entirely offline.

\`\`\`bash
(cd client/aztec-sdk && npm ci && npm run build)
\`\`\`

Save as \`offline.mjs\` in the repository root and run \`node offline.mjs\`. This reads a frozen AZTEC/USD test vector and turns the certificate into eight capsule components plus the expected feed ID.

\`\`\`js
import { readFileSync } from 'node:fs';
import { prepareConsumption } from './client/aztec-sdk/dist/index.js';

const fixture = JSON.parse(readFileSync('spec/v2-vectors.json', 'utf8'));
const v = fixture.vectors[0];
const q = fixture.quorum_vector;
const bytes = hex => Buffer.from(hex.slice(2), 'hex');
const base64 = hex => bytes(hex).toString('base64');
const wire = {
  header: base64(v.header_hex),
  certificate: base64(q.certificate_hex),
  valueCbor: base64(v.value_cbor_hex),
  schemaCbor: base64(v.schema_cbor_hex),
  manifestCbor: base64(v.manifest_cbor_hex),
};
const config = {
  network: v.network_descriptor, feed: 'AZTEC/USD',
  profile: { kind: 'uint', scale: 6 },
  schemaHash: bytes(v.schema_hash_hex),
  operatorSetId: 100, publicKeys: q.public_keys_hex,
  operatorSetCommitment: BigInt(q.operator_set_commitment_hex),
  aggregationId: 1, maxTtl: 600n, maxAge: 600n,
};
const { header, preview, args } = await prepareConsumption(
  wire, config, { now: 1767000030n },
);
console.log(header.roundId, preview, args.length);
\`\`\`

Expect round **1n**, a uint preview of **123456789n** at scale **6** (123.456789 USD), and **9** SDK components (not contract arguments). Change the fixture clock to \`1767000320n\` and run again: the SDK should reject the expired certificate.

The fixed clock and public test keys are only for replaying this fixture. This historical fixture uses scale 6. The compiled AZTEC/USD policy requires scale 8, so do not submit the fixture to the contract. Never override the clock in a live client. This checks encoding and policy, not signatures. Continue with [a local BTC/USD read](integration.md) or [contract tests](testing.md).
`),X(`guides/explorer`,`Use Explorer`,`docs/explorer.md`,`# Use Explorer

## Trace a BTC/USD quote

1. Open **Overview**. Check the telemetry label first. **DEMO DATA** is a local illustration, not a market quote. Refresh requests a backend poll; it does not make operators sign a new round.
2. In **Feeds**, open **BTC/USD**. A planned entry has no data contract yet. For an implemented feed, look for a round number and copy the V2 attestation digest. A registry entry alone does not guarantee a quote.
3. In **Attestations**, open the row for the same pair and round. Round numbers are shared across feeds. Compare the digest, observation time, expiry and operator set. Copy the base64 certificate to inspect the exact response, not the formatted price.
4. In **Operators**, check which nodes Explorer can reach. A reachable node need not have signed this round. The elected proposer may be the only node with the full certificate.

## Reproduce a historical read

With curl and jq, keep the round fixed even if a new quote arrives between requests:

\`\`\`bash
base=http://127.0.0.1:8080/api/v2/attestations
round=$(curl -fsS "$base/BTC/USD/latest" | jq -er '.roundId') &&
curl -fsS "$base/BTC/USD/$round" |
  jq '{feedId, roundId, digest, observedAt, issuedAt, validUntil, signers, threshold}'
\`\`\`

**Observed** is when the measurement was made. **Issued** is when the attestation was issued. **First seen** is when Explorer indexed it. At expiry the certificate is already unusable. An application may reject it earlier: a 10-minute age limit rejects an 11-minute-old observation even during a 40-minute validity window.

## Read other values

| Feed | Example interpretation | Application rule |
| --- | --- | --- |
| BTC/USD | A mantissa of 6500012345678 at scale 8 means 65000.12345678 USD per BTC | Keep integers for comparisons; round only for display |
| NYSE/MARKET_STATUS | A signed session enum, not a price | Require \`open\` for regular trading; missing data is not \`closed\` |
| DRAND/QUICKNET | A beacon round and 32 randomness bytes | Choose the target beacon before accepting entries; do not let a caller pick a favorable past round |

A quorum authenticates the operators' statement, not the truth of every upstream source. For drand, operators check BLS, not the Aztec consumer. See [feed schemas](../oracle/FEEDS.md).

## When there is no value

- **Demo:** check the [Explorer API](../website/frontend/API_INTEGRATION.md) and browser origin. A cached page is not evidence of live data.
- **Missing this slot:** an older result may still be fresh. Check the observation and expiry separately. For persistent gaps see [operator diagnostics](feed-architecture.md).
- **Feed not listed:** use **Propose a Feed**. Include units, quote direction, sources and required cadence. [Submitting a proposal](feed-proposals.md) does not register a feed.
`),X(`guides/setup`,`Local setup`,`README.md`,`# VDI (Verifiable Data Infrastructure)

**Aztec testnet** · \`0x10d378d5c55e3277904e799f19d146ead8b5de83e682f776b16f6ef33c53cd36\` · SDK: \`aztecTestnet.address\` and \`aztecTestnet.policy\` (set 200).

Read the [Aztec Capsules guide](docs/project/capsules.md) for direct calls and two feeds in one dApp transaction.

VDI lets an Aztec contract use prices, market status and drand randomness
in a private call. Each operator collects its own observations. The contract
requires three of the five operators to sign the same V2 header. It checks
the signatures and decodes the signed value. One VdiConsumer serves all 25 feeds.
Anyone can reuse a fresh round. An update to BTC/USD does not change
the last accepted round for ETH/USD.

Read the [security notes](docs/SECURITY.md)
before deploying a contract or configuring keys.

[Roadmap: VDI 0.4 — Multichain Core](docs/ROADMAP-0.4.md) · [Local EVM pilot](contracts/evm/README.md)

## VDI 0.3.0 · Attestation V2

[What is VDI?](docs/project/overview.md) · [Architecture](docs/project/architecture.md) · [Use cases](docs/project/applications.md) · [Start here](docs/start.md) · [Use Explorer](docs/explorer.md) · [Run the BTC/USD example](docs/integration.md) · [Migrate and check testnet](docs/migration.md) · [Build the website](website/README.md)

## One deployment, multiple feeds

- [Read prices, sessions and randomness at one address](docs/project/multi-feed.md).
- [Inspect all 25 feed IDs and update the compiled registry](docs/project/registry.md).
- [Build the Aztec workspace](contracts/README.md) and [check the ABI](contracts/aztec/vdi_consumer/README.md).

The SDK selects the feed with \`forFeed(policy, name)\`. A schema describes how to
decode an answer, not which asset it belongs to. The calling application must
bind the expected feed ID to its own business rule.

## Run a local quorum

From the repository root, use Docker with Compose v2 and Bash. Copy the
environment template only on first setup. Fill in the [provider credentials](oracle/PROVIDERS.md)
before starting the nodes. Missing credentials can leave feeds without data.

\`\`\`bash
cp -n oracle/.env.example oracle/.env
# Edit oracle/.env locally. Never commit it.
test -f quorum/operator_set.json || bash quorum-init.sh
docker compose -f docker-compose.quorum.yml up -d --build
curl -fsS http://127.0.0.1:18081/ready
curl -fsS http://127.0.0.1:8080/api/v2/overview
\`\`\`

Open [Explorer](http://127.0.0.1:8080). New data appears after a proposer collects three signatures and Explorer polls it.
The [operator guide](oracle/typed-v2-runtime.md) covers ports, logs, signing
and shutdown. Local keys and the in-process signer are for testing only.

## Documentation

| Task | Guide |
| --- | --- |
| Data flow and verification | [Architecture](docs/feed-architecture.md), [Quorum](docs/QUORUM.md) |
| Go services | [Oracle](oracle/README.md), [Explorer backend](oracle/cmd/backend/README.md) |
| Add a feed or data source | [Feeds](oracle/FEEDS.md), [Providers](oracle/PROVIDERS.md), [Proposals](docs/feed-proposals.md) |
| Integrate an application | [TypeScript SDK](client/aztec-sdk/README.md), [Aztec contracts](contracts/README.md) |
| Protocol and API | [Wire specification](spec/attestation-v2.md), [Vectors](spec/v2-vectors.json), [HTTP API](docs/api/v2.md), [OpenAPI](spec/openapi-v2.yaml) |
| Submit a change | [Contributing](CONTRIBUTING.md), [Tests and local E2E](docs/testing.md) |
`),X(`guides/integration`,`Node.js to Aztec`,`docs/integration.md`,`# Node.js to Aztec

This example prepares a BTC/USD read against the [local quorum](../README.md#run-a-local-quorum). The first two steps need Node ≥24.15, npm and Go 1.27.5, but no wallet. Run from the repository root.

## 1. Build the SDK and check the public keys

\`\`\`bash
(cd client/aztec-sdk && npm ci && npm run build)
(cd oracle && go run ./cmd/vdi-commitment ../quorum/operator_set.json)
\`\`\`

Expect **3 of 5** and a hexadecimal commitment. The registry must come from your own setup or an independently authenticated release. Never obtain both the certificate and your trust policy from the same unchecked HTTP response.

## 2. Prepare a price

Save this as \`price.mjs\` at the repository root. Run \`node price.mjs\`. The script reads only the public registry. It uses the exact descriptor string from local Compose, including key order and spacing.

\`\`\`js
import { readFileSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import {
  VdiClient, forFeed, consumerConstructorArgs,
} from './client/aztec-sdk/dist/index.js';

const registry = JSON.parse(readFileSync('quorum/operator_set.json', 'utf8'));
const summary = execFileSync('go', [
  'run', './cmd/vdi-commitment', '../quorum/operator_set.json',
], { cwd: 'oracle', encoding: 'utf8' });
const commitment = summary.match(/operator_set_commitment:\\s*(0x[\\da-f]+)/i);
if (!commitment) throw Error('Missing operator commitment');

export const policy = {
  network: '{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}',
  publicKeys: registry.operators.sort((a, b) => a.id - b.id)
    .map(op => op.pk_x + op.pk_y.slice(2)),
  operatorSetId: registry.id,
  operatorSetCommitment: BigInt(commitment[1]),
  maxTtl: 2400n, maxAge: 600n,
};
export const config = forFeed(policy, 'BTC/USD');
export const deployArgs = await consumerConstructorArgs(policy);
export const client = new VdiClient('http://127.0.0.1:8080/api');
const { header, preview } = await client.prepare(config);
if (preview.kind !== 'uint') throw Error('Expected price');
const digits = preview.value.toString().padStart(9, '0');
console.log('Unverified preview', header.roundId,
  digits.slice(0, -8) + '.' + digits.slice(-8), 'USD per BTC');
\`\`\`

Expect a round and a price with eight decimal places. The SDK checks policy, structure and commitments, **not Schnorr signatures**. Never settle against this output. In a browser app, ship the reviewed public policy instead of importing Node filesystem or process APIs. For package installation see the [SDK guide](../client/aztec-sdk/README.md).

## 3. Connect your Aztec application

[Compile and generate bindings](../contracts/README.md). The following is application code, not another standalone script. Supply your generated VdiConsumerContract, connected wallet and account address (\`from\`), and the policy, config, client and deployArgs from step 2. Supply existingAddress as an AztecAddress or null. Import the SDK from your installed package. Deploy once for the entire registry; if the consumer already exists, use its trusted instance instead.

\`\`\`js
import { Fr } from '@aztec-labs/aztec.js/fields';
import { Capsule } from '@aztec-labs/aztec.js/tx';
import { buildVdiCapsule } from '@vdi-protocol/aztec-sdk';
import { decodeConsumerResult, forFeed } from '@vdi-protocol/aztec-sdk';

// Use a trusted AztecAddress for an existing deployment.
// Set existingAddress to null only if you intend to deploy and pay fees.
const consumer = existingAddress
  ? VdiConsumerContract.at(existingAddress, wallet)
  : (await VdiConsumerContract.deploy(wallet, ...deployArgs).send({ from })).contract;
const prepared = await client.prepare(config);
const { header } = prepared;
const call = consumer.methods.consume_from_capsule(prepared.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, from, prepared, { Fr, Capsule })] });
const { result } = await call.simulate({ from });
const price = decodeConsumerResult(config.profile, result);
console.log('Simulation', header.roundId, price);

// Submit only when ready to pay fees and update the BTC/USD cursor.
const { receipt } = await call.send({ from });
console.log('Transaction', receipt.txHash);
\`\`\`

Simulation alone does not change state. For a price-gated action, enforce the comparison on the private result **inside your contract**, not in JavaScript. For example, a 60,000 USD threshold at scale 8 is 6,000,000,000,000. Prevent duplicate claims in application state; the [shared consumer](../contracts/aztec/vdi_consumer/README.md) permits repeat reads.

## 4. Switch feeds without redeploying

\`\`\`js
const eth = forFeed(policy, 'ETH/USD');
const quote = await client.prepare(eth);
const sim = await consumer.methods.consume_from_capsule(quote.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, from, quote, { Fr, Capsule })] }).simulate({ from });
console.log(decodeConsumerResult(eth.profile, sim.result));
\`\`\`

BTC and ETH have the same numeric schema. The contract still verifies the expected feed ID separately. A calling contract should select that ID itself. The public replay cursor is per feed. See [session and beacon examples](project/multi-feed.md) for other result types.

## 5. Test a specific round

\`\`\`js
const same = await client.prepare(config, {
  round: header.roundId, lastRound: header.roundId,
});
console.log(same.header.roundId === header.roundId);
\`\`\`

This should print true while the data remains fresh. A newer accepted round can still invalidate the transaction. Fetch again and re-simulate; never extend expiry to force acceptance. For a complete wallet setup and tests across all four profiles, run the [local E2E](testing.md) and inspect its [working code](../client/aztec-sdk/tests/e2e/live.mjs).
`),X(`guides/migration`,`Migration and testnet`,`docs/migration.md`,`# Move to VDI 0.3.0

## Replace the old integration

| Concern | V2 application |
| --- | --- |
| Discovery | Explorer: \`GET /api/v2/feeds\`; operator: \`GET /v2/feeds\`. Preserve the slash in BTC/USD. |
| SDK base URL | Pass the Explorer origin plus \`/api\`, or a bare operator origin. The client adds \`/v2\`. |
| Payload | Pass the complete response to \`prepareConsumption\`. Do not rebuild CBOR from JSON or rely on a displayed signer count. |
| Contract | Regenerate Aztec 6.2.0 bindings. Replace old single-feed instances with one multi-feed consumer. Rebuild the SDK and bindings together: consume_from_capsule takes only the expected feed ID and last_round takes a feed ID. Pass \`consumerConstructorArgs(policy)\` after awaiting it. |
| Replay | The same round and digest can be read again. Older rounds fail. Store a separate claim ID or nullifier for single-use actions. |

V2 is the wire format. Do not rename domain separators, edit frozen vectors or bump feed schema versions to match a release number. Old signed bytes cannot be converted by renaming JSON keys. Obtain a new certificate.

## Upgrade a single-feed installation

1. Rebuild the [contract and bindings](../contracts/README.md) and the SDK from the same revision. The artifact is now \`vdi_consumer_contract-VdiConsumer.json\`.
2. Deploy once with network ID, set ID, commitment, maximum TTL and maximum age. Pick bounds suitable for all enabled feeds. Do not pass the old feed, schema, kind, scale or aggregation arguments.
3. Replace the application’s feed-to-address map with one trusted address. Keep the feed choice in application policy. Attach the capsule and call \`consume_from_capsule(expectedFeed)\`. Query \`last_round\` using the full 32-byte feed ID.
4. Record the last accepted round and digest of each old instance before switching. A new instance does not inherit them. Preserve application claim records and enforce migration floors independently per feed.
5. [Read BTC and ETH](project/multi-feed.md) at the same address. Verify that accepting BTC alone leaves ETH untouched. Check the market and both beacon profiles before retiring the old addresses.

A move between V2 consumer ABIs does not change the certificate format. A fresh V2 certificate can still be used if its policy matches.

## Check the public deployment

Run after deploying both backend and UI. This is a compatibility probe, not a statement that the host is already upgraded. Requires curl and jq.

\`\`\`bash
VDI=https://vdi-aztec.go.altare.global
curl -fsS "$VDI/api/v2/overview" | jq -e '{tickSeconds,currentRound,missingFeeds} | select(.tickSeconds > 0)'
curl -fsS "$VDI/api/v2/operator-set" | jq .
curl -fsS "$VDI/api/v2/attestations/BTC/USD/latest" |
  jq -e 'select(.feedId == "BTC/USD" and .header and .certificate and .valueCbor) | {roundId,observedAt,validUntil}'
\`\`\`

1. A 404 on overview or HTML instead of JSON means the route is not usable. Check the backend release and proxy path before debugging a feed. Do not fall back to demo data.
2. Compare the descriptor bytes, set ID, ordered keys and commitment with independently delivered deployment records. The local one-minute Compose profile is **not** the 15-minute Altare profile. Five processes on one VPS have a common failure domain.
3. Check that the TTL and age budget cover the intended update cadence and proving delay without accepting stale prices. A 600-second age limit deliberately leaves gaps on a 900-second schedule.
4. Run [local tests](testing.md), then test proof generation and inclusion on the intended Aztec network with a funded test account. Record the deployment address, network, set, policy, round and receipt. Never publish wallet secrets or use local genesis accounts on testnet.

A change in slot duration can decrease round IDs. Coordinate a new operator set and fresh consumer state; preserve historical databases and signing locks. Never reset an existing key's voting history to make old rounds acceptable. See [security](SECURITY.md) and the [Altare runbook](../oracle/ALTARE-set200.md).
`)]},{section:`Protocol`,pages:[X(`protocol/wire`,`Attestation V2`,`spec/attestation-v2.md`,`# VDI Attestation V2

Version 2.0.0. The wire format is frozen for SDK and Noir implementations.

V2 defines the attestation envelope, value commitment, signing input,
quorum certificate and consumer checks. Signatures authenticate the operators
and bind them to the header. They do not establish whether a source reported
accurate data. Source proofs such as zkTLS are outside this specification.

The key words **MUST**, **MUST NOT**, **REQUIRED**, **SHOULD**, **SHOULD NOT**, and **MAY** are to be interpreted as normative requirements.

## 1. Design goals and non-goals

### 1.1 Goals

- Bind a typed off-chain value to its feed, schema, network, validity interval, round, operator set, and source-evidence commitment.
- Make the signed representation deterministic across Go, TypeScript, and Noir.
- Preserve inexpensive verification in Aztec for the initial classical suite.
- Support threshold/quorum certificates without trusting the coordinator or leader.
- Permit additional signature suites without changing the semantic data model.
- Keep source-authenticity proofs (including zkTLS) modular and independently verifiable.

### 1.2 Non-goals

- Encrypting attestation values. Confidentiality is provided by the consuming application's private execution and data-handling model, not by mandatory VDI payload encryption.
- Proving that an external statement is objectively true. A signature proves that operators attested to a value; it does not prove the source was honest or correct.
- Requiring zkTLS, TLS, or any particular source-proof system in the V2 core.
- Defining feed-specific business policy, price bounds, acceptable spread, or source allowlists.

## 2. Protocol model

A V2 attestation consists of:

1. **Canonical value bytes**: the typed value encoded according to a registered schema.
2. **V2 header**: fixed-width metadata and a commitment to the canonical value bytes.
3. **Quorum certificate**: signatures from the configured threshold of distinct operators over the same header digest.
4. **Evidence bundle (optional)**: source reports, signed API responses, zkTLS proofs, or other artifacts whose manifest is committed by \`source_commitment\`.

The signed object is the V2 header. The canonical value bytes are authenticated because the header contains \`value_hash\`, which MUST be recomputed by the consumer or an application-specific verifier before the value is used.

The certificate MUST contain signatures over one identical header digest. A coordinator MUST NOT be trusted to choose or substitute the value, header fields, or signer identities.

## 3. V2 header encoding

### 3.1 Fixed layout

The V2 header is exactly **217 bytes**. All integers are unsigned, fixed-width, and big-endian. There is no padding, no implicit alignment, and no optional field omission. A verifier MUST reject any header whose length is not exactly 217 bytes or whose domain/version is not recognized.

| Offset | Field | Type | Bytes | Requirement |
|---:|---|---|---:|---|
| 0 | \`domain\` | bytes | 16 | ASCII \`VDI-ATTEST-V2\` followed by 3 zero bytes |
| 16 | \`version\` | u8 | 1 | MUST equal \`2\` |
| 17 | \`suite_id\` | u8 | 1 | Signature/hash profile identifier; see section 7 |
| 18 | \`network_id\` | bytes32 | 32 | Canonical network identifier; see section 3.2 |
| 50 | \`feed_id\` | bytes32 | 32 | Stable feed identifier; see section 3.3 |
| 82 | \`schema_hash\` | bytes32 | 32 | SHA-256 of canonical schema document bytes |
| 114 | \`value_hash\` | bytes32 | 32 | Commitment to canonical value bytes; see section 4 |
| 146 | \`observed_at\` | u64 | 8 | Unix seconds for the observation represented by the value |
| 154 | \`issued_at\` | u64 | 8 | Unix seconds when the VDI quorum finalized the attestation |
| 162 | \`valid_until\` | u64 | 8 | Exclusive expiry timestamp |
| 170 | \`round_id\` | u64 | 8 | Strictly increasing per \`(network_id, operator_set_id, feed_id)\` |
| 178 | \`operator_set_id\` | u32 | 4 | Selects the trusted operator set in consumer configuration |
| 182 | \`source_count\` | u16 | 2 | Number of source observations included in aggregation; zero only when schema policy explicitly permits it |
| 184 | \`aggregation_id\` | u8 | 1 | Registered aggregation method identifier |
| 185 | \`source_commitment\` | bytes32 | 32 | Commitment to a canonical evidence manifest; zero means no evidence manifest supplied |

Total: **217 bytes**.

### 3.2 Network identifier

\`network_id\` is a 32-byte protocol-level identifier, not an unqualified integer chain ID. It MUST be derived from a canonical network descriptor and MUST distinguish deployments that must not share attestations. The exact descriptor-to-ID function is fixed as:

\`network_id = SHA-256(UTF8("VDI-NETWORK-V1") || 0x00 || canonical_network_descriptor)\`

The descriptor MUST include at least the ecosystem, chain/network identifier, and deployment environment. For Aztec it MUST distinguish mainnet, testnet, and devnet deployments. A consumer MUST compare the header value with a locally configured expected \`network_id\`; it MUST NOT accept a network identifier supplied only by the capsule.

### 3.3 Feed identifier

Derive the feed identifier as follows:

\`feed_id = 0x00 || SHA-256(UTF8(feed_name))[0:31]\`

The feed name is exact, case-sensitive UTF-8. The leading zero byte ensures the value is below 2^248 when interpreted as a big-endian integer. A registry MUST prevent two active feed definitions from intentionally sharing a feed ID.

### 3.4 Schema hash

\`schema_hash\` identifies the type and interpretation of the value. It is SHA-256 over the canonical schema document bytes. The initial schema serialization MUST use deterministic CBOR (RFC 8949 deterministic encoding). Schema documents MUST define field names, types, units, scale/precision, nullability, and semantic constraints. A schema change that alters interpretation MUST produce a new \`schema_hash\`.

A consumer MUST pin or explicitly allowlist the expected schema hash. It MUST NOT infer units or type semantics from the feed name alone.

### 3.5 Time and round invariants

A valid header MUST satisfy:

- \`observed_at <= issued_at\`;
- \`issued_at < valid_until\`;
- \`valid_until - issued_at\` MUST NOT exceed the consumer's configured maximum TTL;
- \`now >= issued_at\` and \`now < valid_until\` at acceptance;
- \`now - observed_at <= max_age\`, with underflow prevented by first checking \`now >= observed_at\`;
- a new update MUST have a \`round_id\` greater than the last accepted round for \`(network_id, operator_set_id, feed_id)\`.

An update and a read are separate operations. The shared oracle permits any
caller to read the current round repeatedly. Each read MUST verify the same
signed header digest and satisfy all time and certificate checks. Reading
does not advance the round. Older rounds and conflicting headers for the
current round MUST be rejected. This does not change the operator voting
rules or the wire format.

The consumer MAY apply stricter feed-specific freshness and value policies.

## 4. Canonical value encoding and commitment

### 4.1 Value bytes

The value is encoded using deterministic CBOR according to the schema identified by \`schema_hash\`. The encoded value MUST be a single CBOR data item. Indefinite-length items, duplicate map keys, non-canonical integer encodings, floating-point values, and undefined/simple values not explicitly allowed by the schema MUST be rejected.

For numeric feeds, the schema SHOULD use integer fixed-point values rather than binary floating-point. For example, a price schema can define an integer mantissa and a fixed decimal scale. Negative values are permitted only when the schema explicitly declares a signed numeric type. The initial Go and TypeScript reference encoders support null, booleans, signed/unsigned integers, UTF-8 strings, byte strings, arrays, and string-keyed maps; floats, tags, indefinite-length items, and unsupported host-language values MUST be rejected. The first Aztec Noir verifier profile accepts canonical value and manifest byte strings up to 256 bytes each.

### 4.2 Value hash

The value commitment is:

\`value_hash = SHA-256(UTF8("VDI-VALUE-V2") || 0x00 || schema_hash || u32be(len(value_bytes)) || value_bytes)\`

The length is the exact byte length and MUST fit in u32. Implementations MUST hash the exact canonical bytes; they MUST NOT decode and re-encode using implementation-dependent rules before checking the commitment.

SHA-256 is selected here for a simple, portable commitment to canonical CBOR. The protocol-level length field is u32. The original Noir profile allows 256 value bytes; the typed Aztec consumer allows 384 to accommodate chained drand beacons. Both allow 256 manifest bytes and recompute SHA-256 in-circuit using noir-lang/sha256 v0.3.0. These are compile-time witness bounds, not changes to the header or commitment preimages. The V2 header signature profile is independent of this value-commitment hash. A future hash-suite migration requires a new protocol version or an explicitly specified new header profile; implementations MUST NOT silently substitute another hash.

### 4.3 Privacy

V2 does not encrypt \`value_bytes\`. An application MAY keep the bytes inside an Aztec private execution context or reveal only derived outputs. The VDI protocol MUST NOT claim confidentiality merely because the header contains a hash. A hash can leak low-entropy values through guessing.

## 5. Source evidence commitment

\`source_commitment\` binds an attestation to a canonical evidence manifest. The manifest MUST use deterministic CBOR and MUST identify, for each observation where available:

- source identifier and endpoint/resource identity;
- observation timestamp;
- hash of the exact response bytes or source-provided signed message;
- extraction/normalization rule identifier and version;
- optional proof artifact digest and proof-system identifier.

The commitment is:

\`source_commitment = SHA-256(UTF8("VDI-SOURCES-V2") || 0x00 || u32be(len(manifest_bytes)) || manifest_bytes)\`

If no manifest is supplied, the field MUST be 32 zero bytes. \`source_count\` MUST still accurately describe the observations used by the aggregation policy. The reference and typed Aztec Noir profiles cap manifest bytes at 256 and recomputes the commitment in-circuit; a zero commitment requires an empty manifest. A non-zero source commitment proves only that the signed header is bound to a particular manifest; it does **not** prove that the source endpoint was authentic or that the source's statement was true.

The future zkTLS integration MUST verify the proof against the committed source response and extraction rule. It MUST NOT treat \`source_commitment\` alone as a zkTLS proof. The evidence bundle may be stored off-chain; the commitment makes substitution detectable.

## 6. Attestation digest

The initial V2 classical suite uses Poseidon2 over the fixed header bytes, packed injectively into BN254 field elements.

1. Split the 217-byte header into 31-byte chunks, most-significant byte first.
2. There are exactly 7 full chunks and no partial chunk. Each chunk is interpreted as an unsigned big-endian integer; each is strictly below 2^248 and therefore fits in the BN254 field without reduction.
3. The result is 7 field elements (\`7 × 31 = 217\`).
4. Compute \`header_digest = Poseidon2::hash(fields, 7)\` using the pinned Aztec/Barretenberg Poseidon2 implementation and its documented length/capacity behavior.

The [shared vectors](./v2-vectors.json) are normative interoperability fixtures. Implementations MUST reproduce the digest exactly, independent of library or toolchain.

The signature MUST cover the digest of all 217 bytes. No field may be excluded from the signed representation.

## 7. Cryptographic suites

\`suite_id\` is part of the signed header and selects the signature profile. A quorum certificate MUST use one suite ID consistently; mixed-suite certificates MUST be rejected.

| \`suite_id\` | Name | Status | Definition |
|---:|---|---|---|
| \`0x01\` | \`POSEIDON2_GRUMPKIN_SCHNORR_V2\` | Frozen | Poseidon2 header digest and Schnorr over Grumpkin, with a V2-specific signature domain separator |
| \`0x02\` | \`ML_DSA_65_SHAKE256\` | Reserved / research | ML-DSA-65 per FIPS 204; off-circuit verification only until a feasible, reviewed Aztec/Noir verification strategy is demonstrated |

Unknown suite IDs MUST be rejected. Implementations MUST NOT downgrade to another suite when verification fails. The operator set configuration MUST explicitly allowlist suite IDs.

### 7.1 Classical signature profile

The initial profile uses Grumpkin Schnorr with a V2-specific challenge domain separator. The reference profile fixes the following values for cross-language implementation:

- Challenge DST text: UTF-8 \`vdi_attest_v2_schnorr\` (21 bytes), packed little-endian into one BN254 field element, then hashed as \`Poseidon2::hash([packed], 1)\`. The resulting field element is \`0x0278e203ce618f82aa5b9060531809282eff547e0ff7c45d6cd8725a452a2c40\`.
- Challenge: \`e = Poseidon2([DST, R.x, P.x, P.y, header_digest], 5)\`.
- Deterministic reference nonce: \`k = SHA-256(ASCII("VDI-SCHNORR-NONCE-V2") || 0x00 || sk32 || header_digest32 || ctr) mod n\`, trying \`ctr = 0..254\` until \`k != 0\` and \`s != 0\`. This is for reproducible test vectors only; production MUST use a reviewed secure nonce source.
- Signature equation: \`s = k - e*sk mod n\`; verification reconstructs \`R = s*G + e*P\`, rejects infinity, and checks the challenge equality.
- Wire signature: \`s\` (32-byte big-endian) followed by \`e\` (32-byte big-endian). \`s\` MUST be in \`[1,n)\`, and \`e\` MUST be in \`[1, Fr)\`.
- Public key wire encoding: affine \`x\` (32-byte big-endian) followed by affine \`y\` (32-byte big-endian). The public key is trusted configuration, not certificate data.
- Noir scalar inputs use low/high 128-bit limbs, least-significant limb first.

The Go implementation is a non-constant-time reference signer and MUST NOT be used with production keys. The DST and signature encoding are frozen. Independent verifier conformance and production signer review are separate release gates.

Each operator signs the same \`header_digest\` using its own registered key. The public key MUST come from the consumer's trusted operator-set configuration, never from an untrusted capsule.

The Go reference signer is explicitly documented as non-constant-time and PoC-only. It MUST NOT be promoted to production V2 signing. Production signing requires a reviewed constant-time implementation or an HSM-backed signing path, secure nonce generation, key rotation procedures, and secret-key isolation.

### 7.2 Post-quantum profile

ML-DSA-65 is reserved as a future profile. Its inclusion in the suite registry does not imply that Aztec circuits can efficiently verify it. The first V2 implementation MUST NOT claim post-quantum security unless the full certificate verification path actually verifies ML-DSA-65 under the specified trust model. Hybrid signatures MAY be considered in a later profile, but must define whether both signatures are mandatory and how quorum is counted.

## 8. Quorum certificate

The certificate contains:

- \`header\`: exactly 217 bytes;
- \`signer_bitmap\`: exactly ceil(n/8) bytes for the n configured keys; index i is bit (i mod 8), least-significant bit first, in byte floor(i/8); unused high bits MUST be zero;
- \`signatures\`: one signature per set bit, ordered by ascending operator index;

These fields are concatenated without length prefixes. For suite 0x01 the exact size is 217 + ceil(n/8) + 64 × popcount(bitmap) bytes. Trailing bytes MUST be rejected. Evidence locators, if supplied, are outside the certificate.

The operator set configuration defines \`operator_set_id\`, network scope, suite allowlist, ordered public keys, threshold \`t\`, maximum operator count \`n\`, and configuration/version commitment. A valid certificate MUST satisfy \`1 <= t <= n\`, contain at least \`t\` distinct signers, and contain no signer index outside the configured set. Duplicate signatures or duplicate signer indices MUST be rejected.

For the current VDI deployment, the intended configuration is **3-of-5**. This is configuration, not a universal protocol constant. The consumer MUST load the threshold and keys from trusted state/configuration. It MUST NOT trust a threshold, key list, or signer count supplied by the certificate itself.

All signatures MUST verify against the same \`header_digest\`. The leader/coordinator is transport infrastructure only and has no authority to alter the signed header or manufacture quorum membership.

## 9. Operator aggregation requirements

The attestation format does not mandate one aggregation algorithm for all feeds. \`aggregation_id\` identifies a registered method whose exact behavior is defined by the feed schema/policy. Unknown aggregation IDs MUST be rejected unless the consumer explicitly allows an opaque commitment-only use case.

For price feeds, the existing VDI median/outlier-filtering policy may be retained as a feed policy. The proposal and each signer MUST be able to independently reproduce the resulting canonical value and relevant evidence manifest from the included reports. A leader MUST NOT be able to choose an arbitrary subset without detection. Each operator MUST enforce its persistent one-vote-per \`(network_id, operator_set_id, feed_id, round_id)\` guard before releasing a signature.

A signature attests that an operator approved the complete V2 header under its configured policy. It does not, by itself, prove that the operator independently fetched every source; that assurance comes from the operator protocol and, later, verifiable source evidence.

## 10. Consumer verification

A consumer MUST perform all of the following before accepting a V2 attestation:

1. Check exact header length, domain, version, and supported \`suite_id\`.
2. Check \`network_id\` against locally configured expected network.
3. Check \`feed_id\`, \`schema_hash\`, and \`operator_set_id\` against locally configured expectations.
4. Check all structural timestamp and round invariants in section 3.5.
5. Recompute \`value_hash\` from the exact canonical value bytes and pinned schema; reject mismatch. Enforce the selected circuit profile's value bound (see section 4).
6. Recompute \`source_commitment\` from the exact deterministic-CBOR evidence manifest bytes; reject mismatch. The Aztec Noir profile currently bounds manifest bytes to 256 bytes. A zero commitment requires an empty manifest. A matching commitment proves only that the manifest bytes were not changed; it does not prove source authenticity or truth.
7. Verify at least the configured threshold of distinct signatures against the trusted operator-set keys and the same header digest.
8. Apply feed/application-specific value constraints.
9. For a new update, persist the accepted round and header digest atomically with consumption. A repeated read of the current header does not change them.

A consumer MUST reject an attestation if any required check fails. It MUST NOT update the last accepted round before all checks and the consuming action succeed atomically.

### 10.1 Aztec private consumption

The intended Aztec flow is private verification and private consumption. The raw value and application state SHOULD remain private unless the application explicitly chooses to reveal them. The V2 Noir verifier accepts the canonical value bytes and evidence-manifest bytes as private witnesses and recomputes their SHA-256 commitments in-circuit. The consuming application MUST derive the value it uses from those exact committed bytes (or prove an equivalent decoding relation); it MUST NOT verify one byte string and consume a separately supplied, unbound value. Capsule transport is not itself a trust boundary: all cryptographic and policy checks MUST be performed by the consuming contract or a circuit whose result is cryptographically bound to the consumed value.

The V2 implementation MUST account for Aztec's capsule lifecycle and current APIs; it MUST NOT depend on deprecated capsule operations. Exact capsule field layout is an SDK/contract transport concern and MUST preserve the canonical 217-byte header, value bytes, and quorum certificate without lossy conversion.

## 12. Required test vectors and conformance

Before an implementation claims full conformance, its test suite MUST cover at least:

- one numeric fixed-point value;
- one negative signed numeric value where schema permits it;
- one boolean value;
- one UTF-8 string value;
- one structured/map value with deterministic key ordering;
- one value at the maximum supported CBOR length;
- one non-empty source manifest and one zero source commitment;
- one valid single signature and one valid 3-of-5 certificate (both are now represented in \`spec/v2-vectors.json\`);
- wrong network, feed, schema, operator set, suite, domain, version, and malformed-length cases;
- modified value bytes, modified header field, modified signature, duplicate signer, insufficient quorum, expired attestation, stale observation, older rounds and conflicting same-round headers;
- successful repeated reads of the same fresh header by the same and different callers.

Go, TypeScript, and Noir MUST agree byte-for-byte on the header, value bytes, value hash, header digest, signature encoding, signer bitmap, and certificate verification outcome. The [frozen fixtures](./v2-vectors.json) include six value examples and a complete 3-of-5 certificate using the first example's header. The remaining boundary and rejection cases above are conformance requirements, not additional wire encodings.

## 13. Compatibility and release policy

2.0.0 freezes the bytes and their interpretation for suite 0x01. SDK and Noir implementations MUST target these bytes; a mismatch is a conformance failure, not permission to regenerate expected bytes. An incompatible header, commitment, signature or certificate change requires a separately identified protocol version or suite. Documentation clarifications and additional test vectors may not alter existing examples.

The freeze does not certify the Go deployment, a production signer or a compiled Noir verifier. SDK transport, capsule layout, feed registries, deployment policy and evidence retrieval can evolve separately without reinterpreting signed bytes. Cross-language verification remains a release gate for each consumer.
`,`v2.0.0`),Z(`protocol/payload-encoding`,`Payload encoding`,`encoding`,`# Payload encoding

Explorer shows a human-readable answer and the bytes used to verify it. These serve different purposes. Two clients might print the same price as 1.5 and 1.50000000. Neither string is the signed representation.

## What travels over HTTP?

| Field in Explorer | Contents |
| --- | --- |
| value | Convenience JSON for display |
| schemaCbor | Rules for interpreting the answer |
| valueCbor | Canonical encoded answer |
| manifestCbor | Evidence metadata, when present |
| header | Fixed 217-byte statement containing commitments |
| certificate | The same header, signer bitmap and signatures |

Binary fields use base64 in JSON. Decode once. CBOR is the underlying binary format; base64 is only a way to carry those bytes in text.

## Why the schema matters

For a numeric feed, the unit and decimal scale are part of the schema. The value commitment binds the encoded answer to that schema. The contract must check its expected schema and use the number it decoded from the committed bytes. A separate caller-supplied price is not authenticated by verifying a certificate.

The current consumer pads the value to 384 bytes and the manifest to 256 bytes for fixed-size Noir arguments. Actual lengths travel separately. Padding is not part of the original CBOR. Use the [SDK](../../client/aztec-sdk/README.md) rather than constructing the arrays by hand.

Next: [how operators sign](signatures.md) and the [wire specification](../../spec/attestation-v2.md).
`),Z(`protocol/signatures`,`Poseidon2 and Schnorr`,`signatures`,`# Poseidon2 and Schnorr

A certificate answers two questions: which exact statement was signed, and which members of the trusted set signed it?

## One digest for the entire header

SHA-256 commitments in the header bind variable-length artifacts such as the value and manifest. For the signing digest, the V2 implementation splits the 217-byte header into seven consecutive 31-byte groups. Each group is read as a big-endian integer. Poseidon2 hashes the seven field elements in order.

Changing the feed, network, expiry or any other header field changes what the signatures must authenticate. Hashing the displayed JSON is not equivalent.

## Three signatures, not one combined signature

The current consumer expects three distinct Grumpkin Schnorr signatures on that digest. For example, bitmap 0x15 selects positions 0, 2 and 4 in the trusted ordered list. If the operator IDs are 1 through 5, that means operators 1, 3 and 5.

The certificate is **410 bytes**: 217 for the header, one for the bitmap and 192 for three signatures in ascending position order. Correct length alone proves nothing about authenticity.

## Checking an implementation

Start with the [frozen vectors](../../spec/v2-vectors.json). Compare header bytes, digest, signer order and decoded result across implementations. The [offline example](../offline.md) exercises SDK preparation only. Run the [cross-language tests](../testing.md) for verifier coverage. Use the [protocol specification](../../spec/attestation-v2.md) for exact encodings.
`)]},{section:`Oracle`,pages:[X(`oracle/architecture`,`How VDI works`,`docs/feed-architecture.md`,`# V2 feed pipeline

| Stage | Implementation | Output |
| --- | --- | --- |
| Register | [Feed registry](../oracle/internal/typedfeeds/registry.go) | Feed ID, handler, schema version and policy |
| Observe | [Providers](../oracle/internal/providers/) and [aggregation](../oracle/internal/aggregator/) | Numeric quotes, exchange state or a verified drand beacon |
| Encode | [Typed values](../oracle/internal/typedfeeds/v2.go) and [V2 codec](../oracle/internal/attestv2/) | Deterministic CBOR, value and manifest commitments, 217-byte header |
| Sign | [Runtime](../oracle/internal/typedfeeds/runtime.go) and [store](../oracle/internal/store/) | A quorum certificate and its original artifacts on the proposer |
| Index | [Explorer poller](../oracle/internal/explorer/poller.go) | Verified certificate history across operators |
| Prepare | [TypeScript SDK](../client/aztec-sdk/README.md) | Typed preview and padded private witnesses |
| Consume | [Aztec consumer](../contracts/aztec/vdi_consumer/README.md) | Private result, public timing checks and replay cursor |

## Diagnosing missing data

If a feed appears in the registry but has no current value, check the
provider response and the elected proposer for that round. Other nodes
may return 404. Explorer keeps historical certificates after expiry. Check [operator readiness and feed data](api/v2.md) separately.

Numeric collection groups requests by provider within an operator round.
Market status and drand have their own handlers. Each feed has an elected
proposer; [quorum](QUORUM.md) is per header, not per HTTP response.

## Consumer configuration

Pin the deployment network, operator commitment and time bounds independently
of the server. The [compiled registry](project/registry.md) pins schema, scale,
decoder and aggregation for each expected ID. Use [one consumer](project/multi-feed.md)
for the whole registry. Preserve raw CBOR and certificate bytes; JSON
display values can lose precision. The contract updates the last accepted
round for that feed only if the transaction succeeds. See
[security limitations](SECURITY.md).
`),X(`ops/services`,`Go services`,`oracle/README.md`,`# Go services

[Operator setup and verification](typed-v2-runtime.md)

Use Go 1.27.5 as declared in [go.mod](go.mod). Run these commands from
this directory. Building and unit testing do not require a live quorum.

\`\`\`bash
go build ./...
go vet ./...
go test ./...
go run ./cmd/vdi-node -help
go run ./cmd/backend -help
\`\`\`

## Binaries

| Command | Purpose |
| --- | --- |
| [gen-consumer-feeds](cmd/gen-consumer-feeds/) | Generate matching Noir and SDK policies from [the registry](../docs/project/registry.md), without calling providers. |
| [vdi-node](cmd/vdi-node/) | Current operator. Runs numeric, market and drand feeds together. |
| [backend](cmd/backend/README.md) | Polls operators, verifies certificates and serves Explorer. |
| [genkey](cmd/genkey/) | Local test keys only. Prints a secret to stdout; use the [setup script](../quorum-init.sh) rather than logging its output. |
| [vdi-commitment](cmd/vdi-commitment/) | Validates a public 3-of-5 registry and prints its [commitment](../docs/QUORUM.md). |
| [genv2vectors](cmd/genv2vectors/) | Generates reference examples with public test secrets. Do not overwrite frozen fixtures to resolve a mismatch. |
| [vdi-typed-node](cmd/vdi-typed-node/) | Earlier standalone entrypoint. Not required by the current Compose stack. |

## Follow a request

Start with the [registry](internal/typedfeeds/registry.go), then follow
[collection](internal/aggregator/collect.go), [encoding](internal/typedfeeds/v2.go),
[coordination](internal/typedfeeds/runtime.go) and [persistence](internal/store/typed.go).
The [signer bridge](internal/signer/socket.go) is separate from the
[protocol codec](internal/attestv2/). Explorer uses its own database and
does not sign observations.

See [operating a node](typed-v2-runtime.md), [adding feeds](FEEDS.md),
[provider configuration](PROVIDERS.md) and the [HTTP reference](../docs/api/v2.md).
`),X(`protocol/feeds`,`Feed schemas`,`oracle/FEEDS.md`,`# Feed registry and schemas

[feeds.yaml](feeds.yaml) defines numeric feeds. The [default registry](internal/typedfeeds/registry.go)
adds market status and drand. Query \`GET /v2/feeds\` for the deployed
registry; a definition is not proof that a fresh certificate exists.

| Schema v1 | Feed IDs | Signed CBOR | Aggregation |
| --- | --- | --- | --- |
| uint | Crypto and FX pairs from YAML | Map with unsigned scale and unsigned 64-bit value | 1, median with deviation filtering |
| market_status | NYSE, NASDAQ, LSE followed by /MARKET_STATUS | One text enum | 0 |
| drand_beacon | DRAND/MAINNET, DRAND/QUICKNET | Map with round, randomness, chain_hash, signature, previous_signature and verified | 0 |

For numeric pairs, divide the mantissa by 10 raised to scale. EUR/USD
means USD per EUR; JPY/USD means USD per JPY. Preserve the quote currency.
Use integer arithmetic rather than a JavaScript number for the mantissa.

Market values are \`pre_market\`, \`open\`, \`post_market\`, \`closed\`, \`halted\`
or \`unknown\`. A missing FX response is not a signed unknown or closed
status. For drand, peers independently select the scheduled beacon at the UTC slot boundary minus five seconds. Observed time is the beacon publication time, not HTTP retrieval time. The [Go client](internal/typedfeeds/drand.go)
verifies BLS; the [consumer](../contracts/aztec/vdi_consumer/README.md) checks
the signed metadata and randomness, not BLS itself.

## Add a numeric pair

1. Start from a similar entry in [feeds.yaml](feeds.yaml). Choose a unique
   ID, group, decimal scale and exact provider symbols. Check pair direction.
2. Set min_sources, max_age and max_deviation_pct for observation policy.
   Peer agreement on a proposed value is a separate check. Review the
   [registry](internal/typedfeeds/registry.go) for tolerance defaults.
3. Confirm the [adapters](PROVIDERS.md) can deliver enough independent,
   timely observations. Keep credentials outside YAML.
4. From this directory run \`go test ./internal/config ./internal/aggregator ./internal/typedfeeds\`.
   Apply matching definitions to all operators. Check the feed definition
   and a new certificate through [the API](../docs/api/v2.md).

5. For Aztec support, [regenerate and test the Noir and SDK registries](../docs/project/registry.md) and deploy the updated consumer. The current instance cannot acquire a new ID by polling Explorer.

## Add a new schema

Define semantics in [v2.go](internal/typedfeeds/v2.go), register the handler
and implement peer validation. Test deterministic CBOR and rejection cases.
Extend the SDK decoder and Noir consumer together; a new schema does not
automatically become supported by deployed consumers. Pin the new schema
hash and review value and manifest sizes before deployment.

## When to call a feed live

Catalog categories and planned examples are not an operator registry.
A [proposal](../docs/feed-proposals.md) is a request for review, not a
commitment to ship. Before marking a feed live, document its identity,
units, schema and source independence; check data licensing and redistribution
terms; test normalization, stale data and source failures; and confirm that
fresh certificates can be fetched, verified and monitored. A planned stock,
ETF, commodity or real-world feed should not be advertised as available
solely because an adapter can fetch its data.
`),X(`ops/providers`,`Data providers`,`oracle/PROVIDERS.md`,`# Data providers

Configure keys in a private environment based on [.env.example](.env.example).
The [feed list](feeds.yaml) maps each ID to provider-specific symbols.
A provider returns observations; it does not choose the quorum or sign data.

## Credentials and quotas

| Adapter | Configuration |
| --- | --- |
| coingecko, coinmarketcap | COINGECKO_API_KEY, COINMARKETCAP_API_KEY respectively |
| bybit | Public market data; use the exchange symbol, e.g. BTCUSDT |
| finnhub | FINNHUB_API_KEY; FX rates require the appropriate account entitlement |
| twelve-data | TWELVE_DATA_API_KEY and quota settings below |
| http-json | VDI_HTTPJSON_URL and VDI_HTTPJSON_PATH; see [adapter](internal/providers/httpjson.go) |

[Key selection](internal/providers/api_keys.go) is strict for Finnhub and
Twelve Data. When VDI_PROVIDER_KEY_SLOT is 2, Finnhub reads
\`2_FINNHUB_API_KEY\`. Twelve Data uses \`TWELVE_DATA_API_KEY_1\` through \`TWELVE_DATA_API_KEY_5\`.
TWELVE_DATA_KEY_SLOT takes precedence over that
shared slot for Twelve Data. Only an unset slot uses an unnumbered key.
A missing numbered credential does not silently select another one.

In the local stack, nodes 1 and 4 share Finnhub slot 1. Nodes 2 and 5
share slot 2. Node 3 uses slot 3. Each node uses its own number for
Twelve Data. Nodes that share a key also share its quota.
For separate hosts, give each operator only its own credentials.

| Twelve Data setting | Local Compose default |
| --- | --- |
| TWELVE_DATA_CREDITS_PER_MINUTE | 8 |
| TWELVE_DATA_CREDITS_PER_DAY | 800 |
| TWELVE_DATA_REFRESH | 15m |
| TWELVE_DATA_USAGE_FILE | /data/twelvedata-usage.json per operator |

A batch saves HTTP requests, not symbol credits. Eight symbols every
15 minutes cost approximately 768 credits per day per key before retries.
Use limits appropriate to the account. The adapter retains scheduling state
but does not return an old cached price as a fresh observation. A quota
gap may mean no certificate. Do not relax source-age checks to hide gaps.

## Implement an adapter

1. Implement [Provider](internal/providers/provider.go) in the providers
   package. Register a unique name in init and declare required environment
   names. Keep endpoint and symbol translation inside the adapter.
2. Honor cancellation, bound response sizes and handle rate limits. Return
   quotes keyed by the exact requested symbols. Preserve valid partial
   results when another symbol fails.
3. Preserve decimal text and source timestamps. If the upstream has no
   timestamp, document the use of retrieval time. Do not treat a previous
   close as a current quote.
4. Test malformed data, partial success, missing credentials, cancellation
   and quotas with fixtures. Run \`go test ./internal/providers ./internal/aggregator\`
   from this directory, then [register a feed](FEEDS.md).

For diagnosis use VDI_LOG_LEVEL=debug temporarily. Compare returned symbols,
timestamps, quota errors and aggregation rejections. Redact logs before
sharing. Market sessions and drand use [typed handlers](internal/typedfeeds/)
rather than numeric adapters.
`),Z(`oracle/aggregation`,`Price aggregation`,`aggregation`,`# How a price is formed

VDI makes two different decisions: which quotes an operator accepts and which proposed statement the operators agree to sign.

## Inside one operator

The [feed configuration](../../oracle/feeds.yaml) specifies the provider symbols, scale, minimum source count and deviation policy. Numeric collection groups provider requests. The aggregator filters quotes and the numeric handler calculates the median from accepted decimal strings at the configured precision.

For example, suppose the accepted quotes are 99.90, 100.00 and 100.30. The median is 100.00. If only 99.90 and 100.30 remain and two sources suffice, the midpoint is 100.10. If the minimum is three, there is no answer. Missing quotes are not zeros.

## Across operators

The proposer sends a specific value. A peer checks it against its own observation and the feed's agreement tolerance. The peer signs the proposed header if it accepts it. The proposer does not take a second median of five signed prices.

The number of contributing sources and the number of operator signatures measure different things. Operators can share providers or quota limits. Even three valid signatures cannot remove a common upstream error.

## Other feed types

A market session is an enum, not an average. For drand, operators select a scheduled beacon and check its chain and signature. See [schemas](../../oracle/FEEDS.md), [provider configuration](../../oracle/PROVIDERS.md) and the [numeric implementation](../../oracle/internal/typedfeeds/registry.go).
`),Z(`oracle/persistence`,`Persistence and recovery`,`persistence`,`# Persistence and recovery

A node restart, an Explorer restart and a contract migration have different consequences. They do not share one database.

## Operator signing state

An operator must remember what it has already signed even if the proposer never completes a certificate. Otherwise a restarted process could sign another header for the same slot. Keep the signing database with its key identity and prevent concurrent writers using independent copies.

If voting history is missing or a backup may be stale, stop signing under that identity. Reconcile durable state or coordinate a replacement set. Do not delete the database and retry.

## Explorer history

Explorer indexes verified certificates for queries across proposers. Retention can remove historical results. A verified conflict is different from an ordinary missing row: the affected feed is quarantined for that set and conflict evidence survives history pruning. Treat HTTP 409 as an incident, not a cache miss.

## Contract state

The shared consumer keeps a separate accepted round and digest for each feed, independently of Explorer. Restoring an earlier Explorer snapshot cannot lower that cursor. Deploying a new consumer creates a separate history, so plan the transition and preserve application-level claim records.

See [operator operations](../../oracle/typed-v2-runtime.md), [Explorer storage](../../oracle/cmd/backend/README.md) and [key management](../SECURITY.md).
`)]},{section:`SDK`,pages:[X(`sdk/typescript`,`TypeScript SDK`,`client/aztec-sdk/README.md`,`## `+u+` v`+t+`

`+`# @vdi-protocol/aztec-sdk

**Aztec testnet** · \`0x10d378d5c55e3277904e799f19d146ead8b5de83e682f776b16f6ef33c53cd36\` · SDK: \`aztecTestnet.address\` and \`aztecTestnet.policy\` (set 200).

[Aztec Capsules: direct and nested calls](../../docs/project/capsules.md)

ESM TypeScript SDK for the Aztec 6 VdiConsumer. Node >=24.15 or a modern
browser with Web Crypto. No runtime dependencies. The root also exports
the original header, canonical CBOR and SHA-256 helpers from ./attestation-v2.

For a runnable local example with public key ordering, schema hashing and decimal formatting, see [Node.js to Aztec](../../docs/integration.md). For upgrades see [V2 migration](../../docs/migration.md).

## Build and install locally

From this package directory run:

\`\`\`bash
npm ci
npm run typecheck
npm test
npm run build
npm pack
\`\`\`

Install the resulting tarball in another project with \`npm install\` and its
path. No registry publication is required. The package is ESM-only and
includes TypeScript declarations. The contract binding and wallet come
from the application, not this SDK.

## Deployment versus read configuration

[One consumer, 25 feeds](../../docs/project/multi-feed.md) covers the complete workflow.

| SDK entry point | Purpose |
| --- | --- |
| \`supportedFeeds\` | Names compiled into this SDK version, not a live availability check |
| \`consumerConstructorArgs(policy)\` | Five deployment arguments, independent of feed |
| \`forFeed(policy, name)\` | Select the registered profile, schema hash and aggregation ID |
| \`client.prepare(config)\` | Fetch the certificate and prepare a V2 capsule payload and expected feed ID |
| \`vdiV2FeedId(name)\` | Derive the full ID for a cursor query without fetching a certificate |
| \`decodeConsumerResult(config.profile, result)\` | Interpret a private result using the same selected profile |

## Prepare an Aztec interaction

Use the contract binding generated by Aztec codegen. Supply the configuration
from your trusted deployment, not from the server returning the certificate.

\`\`\`ts
import { Fr } from '@aztec-labs/aztec.js/fields';
import { Capsule } from '@aztec-labs/aztec.js/tx';
import { buildVdiCapsule } from '@vdi-protocol/aztec-sdk';
import {
  VdiClient, consumerConstructorArgs, decodeConsumerResult, forFeed,
  supportedFeeds, type ConsumerDeployment,
} from "@vdi-protocol/aztec-sdk";

const policy: ConsumerDeployment = {
  network: networkDescriptor, // canonical descriptor, not its hash
  operatorSetId, operatorSetCommitment, publicKeys, // trusted, ordered keys
  maxTtl: 2400n, maxAge: 600n, // local one-minute stack
};
const deployArgs = await consumerConstructorArgs(policy);
const deployment = VdiConsumerContract.deploy(wallet, ...deployArgs);

// One deployed consumer address for the entire registry.
const client = new VdiClient("http://127.0.0.1:8080/api");
console.log(supportedFeeds);
const config = forFeed(policy, "BTC/USD");
const prepared = await client.prepare(config);
const interaction = consumer.methods.consume_from_capsule(prepared.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, accountAddress, prepared, { Fr, Capsule })] });
const { result } = await interaction.simulate({ from: accountAddress });
const decoded = decodeConsumerResult(config.profile, result);
\`\`\`

The example uses the local numeric feed scale and 40-minute TTL. Verify
those values for your deployment. Neither building a deployment nor
simulating an interaction sends a transaction.

## Read another feed at the same address

\`\`\`ts
const session = forFeed(policy, "NYSE/MARKET_STATUS");
const next = await client.prepare(session);
const read = await consumer.methods.consume_from_capsule(next.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, accountAddress, next, { Fr, Capsule })] }).simulate({ from: accountAddress });
console.log(decodeConsumerResult(session.profile, read.result));
const cursor = await consumer.methods.last_round(next.expectedFeed).simulate({ from: accountAddress });
\`\`\`

The only private argument is the expected feed ID, not the schema hash.
A calling contract must bind it to the asset or session it intends to use.
The five constructor parameters apply to every feed. Old bindings are incompatible.
Use the SDK and consumer built from the same registry revision.

## Reusing a round

There is no caller allowlist. Any account or contract can use the same
attestation repeatedly while it is current and fresh. The optional
\`lastRound\` is an inclusive lower bound. The contract also checks that
the header digest for an equal round matches the one already stored.
A newer round replaces the previous one for that feed only. The signed expiry and maximum
observation age apply on every call. Enforce one-time actions in your app.

When upgrading from a single-feed deployment, [migrate the instance](../../docs/migration.md) and regenerate bindings. Never reuse another feed’s lastRound floor.

Use \`client.prepare(config, { round: 123n, lastRound: 122n, signal })\` to
request a specific round. Times are Unix seconds; optional \`now\` overrides
local time for offline tests only. Pass an optional fetch implementation as
the second constructor argument. For already downloaded JSON, use
\`prepareConsumption(wire, config, options)\` instead. Operator snake_case
and Explorer camelCase are supported. Only raw canonical bytes are used.

| Profile | Result |
| --- | --- |
| \`{ kind: "uint", scale: 6 }\` | bigint mantissa and pinned scale |
| \`{ kind: "market_status" }\` | pre_market, open, post_market, closed, halted or unknown |
| \`{ kind: "drand_mainnet" }\` | DRAND/MAINNET beacon round (bigint) and 32 randomness bytes |
| \`{ kind: "drand_quicknet" }\` | DRAND/QUICKNET beacon round (bigint) and 32 randomness bytes |

## Trust boundary

Preflight checks header policy, exact 3-of-5 certificate structure, scalar
ranges, key encodings, commitments and canonical typed CBOR. It does **not**
verify Schnorr signatures or recompute the operator-set commitment. The
contract performs those checks. Neither a successful preflight nor the
\`preview\` returned by it is an authenticated oracle result. The standalone
\`decodeFeedValue(profile, bytes)\` only parses the committed value format.
For drand, operators verify BLS; this SDK checks chain, verified flag,
signature sizes and SHA-256(signature) against randomness.

The consumer ABI uses 384 value bytes and 256 manifest bytes, zero-padded
with explicit lengths. Oversized inputs and extra signatures are rejected.

## Test coverage

Unit tests use frozen V2 vectors, synthetic typed values and mock HTTP.
In the source repository, run \`./scripts/test-e2e.sh\` from the root to
exercise real operator and Explorer responses against a local Aztec network.
See \`tests/e2e/live.mjs\` for the deployment and transaction code.
`.replace(/^# .*\n+/,``),`v`+t)]},{section:`Aztec integration`,pages:[Z(`aztec/capsules`,`Aztec Capsules`,`capsules`,`# Aztec Capsules

The wallet supplies the certificate through PXE. The only private read on VdiConsumer is \`consume_from_capsule(expected_feed)\`. The expected ID comes from the application, not the certificate. There is no alternate method accepting raw certificate arguments.

## Aztec testnet · VDI 0.3.0

- VdiConsumer: \`0x10d378d5c55e3277904e799f19d146ead8b5de83e682f776b16f6ef33c53cd36\`
- Contract class: \`0x0e80d7402e5916bd157fac9262776292ffe3c86e7307bdda8fce142ab34060a8\`
- Deployment transaction: \`0x1e76b0c0e4e3100650d89d1b64a430cede49d2ce2bc7361ec44c2892901315ee\` (finalized, block 138531)
- Operator set 200 · 3 of 5 · max TTL 2400 s · max observation age 1800 s
- Commitment: \`0x1882800b99fe37b401634230a8ed00810bab3358bbd023c554ef7a331205dfdf\`

Use the [SDK preset](../../client/aztec-sdk/src/testnet.ts) and [generated binding](../../contracts/README.md). Supply a connected wallet, the binding and an Explorer API base URL ending in /api that serves set 200. An HTTP endpoint is not a source of trusted keys. The descriptor in this deployment ends with a literal slash; do not normalize it.

\`\`\`js
import { AztecAddress } from '@aztec-labs/aztec.js/addresses';
import { aztecTestnet, VdiClient } from '@vdi-protocol/aztec-sdk';

const policy = aztecTestnet.policy;
const client = new VdiClient(explorerApiUrl);
const consumer = VdiConsumerContract.at(AztecAddress.fromStringUnsafe(aztecTestnet.address), wallet);
\`\`\`

## Read BTC/USD directly

Use Aztec.js 6.2.0 and the [deployment policy and consumer binding](../integration.md). Here \`from\` is your account address, \`consumer\` is the bound contract and \`client\` is a VdiClient pointing at an operator or Explorer API.

\`\`\`js
import { Fr } from '@aztec-labs/aztec.js/fields';
import { Capsule } from '@aztec-labs/aztec.js/tx';
import { createCapsuleClient, vdiV2FeedId, forFeed, decodeConsumerResult } from '@vdi-protocol/aztec-sdk';

const vdi = createCapsuleClient(client, policy, { Fr, Capsule });
const name = 'BTC/USD';
const capsule = await vdi.getCapsule(name, { consumer: consumer.address, scope: from });
const expected = Array.from(await vdiV2FeedId(name));
const read = consumer.methods.consume_from_capsule(expected).with({ capsules: [capsule] });
const { result } = await read.simulate({ from });
console.log(decodeConsumerResult(forFeed(policy, name).profile, result));
\`\`\`

Simulation does not update state. To submit the read, call \`await read.send({ from })\`. Enforce financial decisions inside the private transaction, not against a preview or simulation in JavaScript.

## Two prices inside one dApp

The [example contract](../../contracts/aztec/vdi_consumer/vdi_example/src/main.nr) calls the consumer twice. Its BTC and ETH IDs are fixed. In a real application also pin the trusted consumer address instead of letting a borrower choose a verifier.

Here \`app\` is the deployed VdiExample binding. The capsule target stays the **consumer**. The scope changes to **the immediate caller**, now the dApp. Include that scope when simulating and submitting with the embedded wallet.

\`\`\`js
const capsules = await Promise.all(['BTC/USD', 'ETH/USD'].map(name =>
  vdi.getCapsule(name, { consumer: consumer.address, scope: app.address })
));
const pair = app.methods.prices(consumer.address).with({ capsules });
const options = { from, additionalScopes: [app.address] };
const { result: [btc, eth] } = await pair.simulate(options);
console.log('USD mantissas, scale 8', btc, eth);
const { receipt } = await pair.send(options);
console.log(receipt.txHash);
\`\`\`

## What PXE looks up

The lookup key is the consumer address, the big-endian 32-byte feed ID as a Field, and the caller scope. Feed IDs have a zero prefix. BTC and ETH occupy different slots even when their schema hashes match. Two rounds of the same feed cannot share the same slot and scope in one request.

The [SDK](../../client/aztec-sdk/src/capsule.ts) serializes 884 fields in [Noir order](../../contracts/aztec/vdi_consumer/vdi_consumer_contract/src/capsule.nr). PXE supplies untrusted witness data. The circuit verifies the signed header, quorum and artifacts; the public call checks block time and per-feed replay state. The decoded return stays private, but the public cursor and digest can link a read to a published round.

| Failure | Check |
| --- | --- |
| Missing capsule | Attach it to this interaction and match target, feed and scope |
| Scope not allowed | Include the expected dApp address in additionalScopes, not an arbitrary address from the API |
| Invalid attestation | Check the trusted registry, network descriptor, schema and exact signed bytes |
| Stale or older round | Fetch a fresh certificate and rebuild the capsule; do not reset the cursor |
`),Z(`aztec/multi-feed`,`One consumer, 25 feeds`,`multi-feed`,`# One consumer, 25 feeds

Deploy VdiConsumer once. Use the same address for BTC/USD, a stock exchange session and a drand beacon. **One call reads one certificate.** Switching feeds changes the call arguments, not the contract address.

## What changes between calls?

| Chosen at deployment | Selected on each read | Checked by the contract |
| --- | --- | --- |
| Network, operator set ID and commitment | Expected feed ID | The signed header matches the network, set and requested feed |
| Shared maximum TTL and observation age | A signed round and its artifacts | Time bounds and the last accepted round for this feed |
| Registry compiled into the contract | A matching SDK profile | Schema hash, aggregation ID and decoding rules for this feed |

BTC/USD and ETH/USD use the same USD schema at scale 8. A schema explains how to decode a number. It does not identify the asset. For a BTC loan, the lending contract must supply the trusted BTC/USD ID. If it lets the borrower choose both the certificate and the expected ID, a valid ETH quote could pass the wrong business check.

## Explore the registry without a wallet

From the repository root, build the SDK. This example uses the public local operator registry created by [local setup](../../README.md#run-a-local-quorum). No running operator or provider request is needed. It prints public metadata only.

\`\`\`bash
(cd client/aztec-sdk && npm ci && npm run build)
\`\`\`

Save as \`registry.mjs\` at the repository root and run \`node registry.mjs\`.

\`\`\`js
import { readFileSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import {
  supportedFeeds, forFeed, vdiV2FeedId, consumerConstructorArgs,
} from './client/aztec-sdk/dist/index.js';

const registry = JSON.parse(readFileSync('quorum/operator_set.json', 'utf8'));
const report = execFileSync('go', [
  'run', './cmd/vdi-commitment', '../quorum/operator_set.json',
], { cwd: 'oracle', encoding: 'utf8' });
const match = report.match(/operator_set_commitment:\\s*(0x[\\da-f]+)/i);
if (!match) throw Error('Missing commitment');
export const policy = {
  network: '{"ecosystem":"aztec","network":"testnet","deployment":"vdi-test"}',
  operatorSetId: registry.id,
  operatorSetCommitment: BigInt(match[1]),
  publicKeys: registry.operators.sort((a, b) => a.id - b.id)
    .map(op => op.pk_x + op.pk_y.slice(2)),
  maxTtl: 2400n, maxAge: 600n,
};

const deployArgs = await consumerConstructorArgs(policy);
console.log('Constructor arguments:', deployArgs.length);
console.log('Supported feeds:', supportedFeeds.length);
const hex = bytes => Buffer.from(bytes).toString('hex');
for (const name of ['BTC/USD', 'ETH/USD', 'NYSE/MARKET_STATUS', 'DRAND/QUICKNET']) {
  const config = forFeed(policy, name);
  console.log(name, config.profile.kind,
    hex(await vdiV2FeedId(name)), hex(config.schemaHash));
}
\`\`\`

Expect **5 constructor arguments** and **25 supported feeds**. The first two rows have different feed IDs and identical schema hashes. This checks the local registry, not the availability of a quote. For a different network use its authenticated public configuration, not these local defaults.

## Read three types at one address

In your application, use the installed SDK and a connected wallet. The [deployment walkthrough](../integration.md) supplies the trusted policy, bound consumer, client and sender. This example only simulates calls.

\`\`\`js
import { Fr } from '@aztec-labs/aztec.js/fields';
import { Capsule } from '@aztec-labs/aztec.js/tx';
import { buildVdiCapsule } from '@vdi-protocol/aztec-sdk';
import { forFeed, decodeConsumerResult } from '@vdi-protocol/aztec-sdk';

async function read(name) {
  const config = forFeed(policy, name);
  const prepared = await client.prepare(config);
  const { header } = prepared;
  const { result } = await consumer.methods.consume_from_capsule(prepared.expectedFeed)
    .with({ capsules: [buildVdiCapsule(consumer.address, from, prepared, { Fr, Capsule })] }).simulate({ from });
  return {
    vdiRound: header.roundId,
    answer: decodeConsumerResult(config.profile, result),
  };
}

for (const name of ['BTC/USD', 'NYSE/MARKET_STATUS', 'DRAND/QUICKNET']) {
  const { vdiRound, answer } = await read(name);
  console.log(name, 'VDI round', vdiRound);
  if (answer.kind === 'uint') {
    console.log('Mantissa', answer.value, 'scale', answer.scale);
  } else if (answer.kind === 'market_status') {
    console.log('Regular session open:', answer.status === 'open');
  } else {
    console.log('Beacon round', answer.round, 'randomness', answer.randomness);
  }
}
\`\`\`

A failed read is not a zero price or a closed market. Do not use simulation output to authorize settlement. Enforce the decision on the private result in the same transaction. The drand round identifies a beacon, not the VDI replay cursor.

## Check independent rounds

\`\`\`js
import { vdiV2FeedId } from '@vdi-protocol/aztec-sdk';

async function lastAccepted(name) {
  const id = Array.from(await vdiV2FeedId(name));
  return (await consumer.methods.last_round(id).simulate({ from })).result;
}
console.log(await lastAccepted('BTC/USD'), await lastAccepted('ETH/USD'));
\`\`\`

On a fresh instance both return \`0n\`. Simulation does not change them. Here is what happens after successful submissions, assuming valid signatures and fresh observations:

| Request | BTC cursor | ETH cursor | Outcome |
| --- | ---: | ---: | --- |
| BTC round 42 | 42 | 0 | First BTC read |
| ETH round 41 | 42 | 41 | Allowed even though BTC is at 42 |
| BTC round 42, same digest | 42 | 41 | Reuse allowed |
| BTC round 41 | 42 | 41 | Rejected as a rollback |
| BTC certificate with ETH expected ID | 42 | 41 | Rejected before updating either feed |

The [contract tests](../../contracts/aztec/vdi_consumer/vdi_consumer_test/src/lib.nr) exercise the two independent cursors and the substitution case. For the complete ABI see [Aztec consumer](../../contracts/aztec/vdi_consumer/README.md). For a new feed or schema see [registry changes](registry.md).
`),Z(`aztec/private-execution`,`Private execution`,`privacy`,`# Private execution on Aztec

“Private” describes where the application performs its computation. It does not mean that the oracle price, every input or the fact of using a round is secret.

## Before execution

The wallet retrieves a certificate and the original artifacts. The SDK builds a caller-scoped PXE capsule for the private read. Attach the capsule to the interaction with .with({ capsules: [capsule] }); only the expected feed ID is a private argument. An HTTP service can observe requests, including the feed requested.

## Inside the private call

The consumer verifies membership, signatures, commitments and policy, then decodes the answer from the verified bytes. A calling application can use that private return value in the same transaction. For example, it can compare a private balance with a price without writing the balance to public storage.

## At the public boundary

The consumer enqueues a self-only public check. It enforces block time and the selected feed’s shared round cursor. A failed check reverts the transaction even if private simulation succeeded.

| Visible or linkable | Not written publicly by the consumer |
| --- | --- |
| Feed slot, round, signed digest and observation, issue and expiry times | Decoded value as a separate public storage entry |
| Matching Explorer record when the digest is known | The calling application's private balance or business inputs |

An application can still reveal information through its own events, public writes or branching behavior. Review those separately. See the [consumer ABI](../../contracts/aztec/vdi_consumer/README.md) and [integration walkthrough](../integration.md).
`),X(`contracts/build`,`Build and codegen`,`contracts/README.md`,`# VDI contracts

## EVM pilot

The [EVM verifier](evm/README.md) uses separate test keys and local chains with Fuji and Arbitrum Sepolia IDs. It is not connected to live operators.

\`\`\`bash
(cd contracts/evm && npm ci && npm test)
\`\`\`

## Noir and Aztec

The two packages use different compilers. Run these commands from the
repository root, not from a shared Nargo workspace.

| Package | Responsibility | Toolchain |
| --- | --- | --- |
| [vdi_verifier](aztec/vdi_verifier/README.md) | Stateless header, commitment and quorum checks | Standalone Nargo 1.0.0 |
| [vdi_consumer](aztec/vdi_consumer/README.md) | Private decoding, shared reads, time and rollback checks | Aztec 6.2.0 |

\`\`\`bash
(cd contracts/aztec/vdi_verifier && nargo test)
(cd contracts/aztec/vdi_consumer && aztec compile && aztec test)
aztec codegen contracts/aztec/vdi_consumer/target/vdi_consumer_contract-VdiConsumer.json -o contracts/aztec/vdi_consumer/target/bindings
\`\`\`

Use the generated binding with the [TypeScript SDK](../client/aztec-sdk/README.md).
The consumer is an Aztec workspace scaffolded with \`aztec new vdi_consumer\`.
Do not run that creation command again to build an existing checkout.
The [contract crate](aztec/vdi_consumer/vdi_consumer_contract/src/main.nr) depends
on the verifier by local path. The [test crate](aztec/vdi_consumer/vdi_consumer_test/src/lib.nr)
deploys one instance in Aztec’s test environment and exercises two feeds.
Check the [registry](../docs/project/registry.md) before deploying. Recompile and regenerate
bindings after changing the ABI. Do not commit build artifacts or the
codegen cache. See [integration testing](../docs/testing.md) and
[release limitations](../docs/SECURITY.md).
`),X(`contracts/consumer`,`Aztec consumer`,`contracts/aztec/vdi_consumer/README.md`,`# VdiConsumer (Aztec 6.2.0)

Build with \`aztec compile\` and run \`aztec test\` here. Run
\`bash scripts/test-v2-crosscheck.sh\` from the repository root for Go, standalone
Noir verifier and consumer tests. The Aztec compiler reports Brillig constraint
diagnostics inside aztec-nr 6.2.0; review before production use.

[Read different feed types at one address](../../../docs/project/multi-feed.md) · [Registry and upgrade guide](../../../docs/project/registry.md)

## Deployment policy

Deploy **one VdiConsumer for all 25 feeds**. The constructor takes only
\`(network, set_id, commitment, ttl, age)\`. Network is a 32-byte ID. Both
time bounds are in seconds and apply to every feed. A stricter application
can impose additional bounds. The private result is \`(u64, [u8; 32])\`.

The [registry](vdi_consumer_contract/src/feeds.nr) binds each full feed ID
to the canonical schema hash, decoder kind, scale and aggregation ID.
BTC/USD and ETH/USD share a schema but have different IDs and independent
round histories. The private call checks both ID and schema. The caller
must select its expected ID from trusted application policy, not copy it
from untrusted witnesses. A lending contract must hardcode or otherwise
constrain the allowed ID for its collateral.

The [generator](../../../oracle/cmd/gen-consumer-feeds/main.go) reads the
operator registry and uses its canonical schema encoders. After a registry
change run \`(cd oracle && go run ./cmd/gen-consumer-feeds)\` from the root.
Review both generated files, rebuild the SDK and deploy the new contract
class/instance. New feeds are not automatically enabled by an HTTP server.
A new schema also needs a compatible decoder. There is no admin setter.

| kind | Registry feed | First result | Second result |
|---|---|---|---|
| 0 | uint (all numeric feeds) | unsigned mantissa at configured scale | zeros |
| 1 | NYSE, NASDAQ, LSE market status | enum code | zeros |
| 2 | DRAND/MAINNET | beacon round | randomness |
| 3 | DRAND/QUICKNET | beacon round | randomness |

Numeric aggregation is 1. Market codes: 1 pre_market, 2 open, 3 post_market, 4 closed, 5 halted,
6 unknown. Scale is ignored for nonnumeric feeds. Market and beacon feeds
use aggregation 0. All require nonzero source count. Drand checks chain,
signature sizes, the signed verified flag and SHA-256(signature) against
randomness. BLS verification is performed by operators, not by this circuit.
Beacon rounds are distinct from the VDI replay cursor.

This extended Noir profile accepts 384 value bytes and 256 manifest bytes
to accommodate chained mainnet beacons. Wire bytes and hashes are unchanged.

## Consume an attestation

Generate the [contract binding](../../README.md) and use the
[SDK](../../../client/aztec-sdk/README.md) to derive the deployment arguments
and prepare the call. The only private read is \`consume_from_capsule(expected_feed: [u8; 32])\`.
The feed ID is the big-endian capsule slot. Scope is the immediate caller:
the account for direct calls, or the application contract for nested calls.
The [capsule](vdi_consumer_contract/src/capsule.nr) carries 884 fields, in order:

| Input | Encoding |
| --- | --- |
| header | 217 signed bytes |
| keys | Five ordered affine x/y pairs |
| indices | Three strictly increasing zero-based signer positions |
| limbs | Three rows of s-low, s-high, e-low, e-high (128-bit limbs) |
| value, value_len | Zero-padded CBOR and original byte count |
| manifest, manifest_len | Zero-padded manifest and original byte count |


The [private entrypoint](vdi_consumer_contract/src/main.nr) checks the quorum, then
decodes [numeric](vdi_consumer_contract/src/numeric.nr) or [typed](vdi_consumer_contract/src/typed.nr) bytes. It
enqueues a self-only public call. That call checks block time against
issuance, exclusive expiry and observation age on every call.

## Shared rounds

Within each feed, the first use of a newer round stores its number and signed header digest.
Any caller can submit that same header again, including the original caller.
An equal round with a different digest fails, as does an older round.
Repeated reads still verify the certificate and time bounds but do not
rewrite the stored round. The feed slot, round, digest and three timestamps are public.
The digest can link a read to public Explorer data. The contract does not
write the decoded value to public storage.

Applications that permit only one payout or vote per user must enforce
that rule in their own state. The oracle does not track who has read a round.
Single-feed instances require [migration](../../../docs/migration.md). Regenerate bindings; the previous eight-argument consume call is incompatible.

Use the private return in the same transaction. Simulation alone never
updates the cursor. A revert rolls back consumption. Read \`last_round(feed_id)\`
to inspect the committed cursor. The network ID is stored as [two 128-bit limbs](vdi_consumer_contract/src/packing.nr). The compiled policy table also uses two limbs for each feed ID and schema hash. The constructor receives the network as 32 bytes.
Policy changes require a new instance. Plan replay state across migrations.
`),X(`contracts/verifier`,`Noir verifier`,`contracts/aztec/vdi_verifier/README.md`,`# V2 verifier library

This is a Noir library, not a deployed contract. It accepts byte arrays
and operator witnesses and returns predicates. The calling circuit must
assert success. For stateful consumption use [VdiConsumer](../vdi_consumer/README.md).

## Entry points

- [Public exports](src/lib.nr) include the fixed header length, suite,
  five-key set size, three-signature threshold and commitment helpers.
- [verify_v2_quorum_header](src/attestation_v2.nr) checks header policy,
  both SHA-256 commitments, the pinned operator-set commitment, distinct
  keys, ordered signer indices and all three suite 0x01 signatures.
  The single-signature helper is not a quorum check.
- [operator_set_commitment](src/quorum.nr) hashes the set ID and the five
  ordered affine key pairs. Pin the result independently of the witness.
- [Commitment helpers](src/commitments_v2.nr) hash the declared prefix,
  not fixed-array padding. Value capacity is a compile-time parameter.
  The original fixtures use 256 bytes and the typed consumer uses 384.
  Manifest capacity is 256; zero length represents no evidence.

The verifier's last accepted round argument is a strict update floor. The
shared consumer uses zero for the private check and checks its current
round and digest in the public self-call.

The verifier does not parse application CBOR, authenticate a data source,
read chain time or persist the replay cursor. Callers must bind these checks
to trusted policy and use the exact committed bytes.

## Verify changes

Run \`nargo test\` here with Nargo 1.0.0. From the repository root run
\`bash scripts/test-v2-crosscheck.sh\` for Go and both Noir suites.
Compare changes against the [wire contract](../../../spec/attestation-v2.md)
and [frozen vectors](../../../spec/v2-vectors.json).
`)]},{section:`Security`,pages:[Z(`security/threat-model`,`Threat model and trust`,`trust`,`# Threat model and trust assumptions

The consumer checks that three configured keys endorsed a particular statement. It does not prove an objective market price, honest operation of each machine or uninterrupted service.

| Scenario | What VDI checks | What remains |
| --- | --- | --- |
| A server edits the price | The value must match its signed commitment | A server can refuse to serve data |
| A borrower submits ETH for a BTC loan | The certificate must match the requested feed ID and its registered schema | The lending contract must choose BTC/USD, not let the borrower choose the ID |
| A caller uses another network's quote | The header must match the pinned network and feed | The deployer must choose the right policy |
| A client presents an old certificate | Time limits and the accepted cursor apply | A newer unseen certificate may exist |
| Several operators use one faulty source | Operators apply source and peer checks | Shared errors may pass agreement |
| A caller repeats a payout | The consumer permits a current round to be reused | The application must prevent duplicate payment |

## What three of five means

Three cooperating signing keys can endorse a false statement. Also, two groups of three out of five can overlap in only one signer. If that signer equivocates, a threshold alone does not guarantee a unique certificate. Durable voting locks, proposer checks and conflict handling matter. Do not interpret the threshold as a guarantee against every two-node failure.

## Choose the trust policy before fetching

Obtain the network descriptor, ordered public keys, commitment, schema, aggregation and time limits independently. A server that can supply both a statement and the definition of who is trusted could substitute its own policy. Keep application limits separate from data transport.

Read [operator sets](operators.md), [freshness and replay](freshness.md) and [security guidance](../SECURITY.md).
`),Z(`security/freshness`,`Freshness and replay`,`freshness`,`# Freshness and replay

A certificate can be authentic and still be unusable. Check both the clock and the consumer's accepted history.

## Three clocks

Consider a measurement observed at 12:00:00 UTC, issued at 12:01:00 and expiring at 12:41:00. The consumer allows a maximum TTL of 40 minutes and a maximum observation age of 10 minutes.

| Block time | Decision |
| --- | --- |
| 12:00:59 | Too early: the statement has not been issued |
| 12:10:00 | Age is exactly 600 seconds; the time checks pass |
| 12:10:01 | Too old, despite 31 minutes remaining until expiry |
| 12:41:00 | Expired even if a different policy allowed a longer observation age |

TTL limits the entire interval from issuance to expiry, not the time remaining when fetched. A 40-minute certificate fails a 20-minute TTL policy immediately. Allow time for proving and inclusion. The SDK's local clock does not control the block timestamp.

## One cursor per feed, shared by all callers

Suppose the consumer has accepted BTC/USD round 42 with digest A. This does not affect ETH/USD. For BTC/USD, assuming all other checks pass:

- **42, A:** Alice and Bob can both read it, repeatedly.
- **42, B:** rejected because the header conflicts.
- **41:** rejected even if its expiry is in the future.
- **43:** accepted and advances the cursor. Round 42 can no longer be used.

An SDK lastRound option is an inclusive local floor, not a reservation. Another transaction can advance the cursor before yours lands. Fetch a new certificate and simulate again. See [shared consumer state](../../contracts/aztec/vdi_consumer/README.md).
`),X(`protocol/security`,`Key management and security`,`docs/SECURITY.md`,`# Security and trust boundaries

Report vulnerabilities through
GitHub private vulnerability reporting (Security > Report a vulnerability)
or contact @q_qwaq on X. Do not publish secrets or sensitive logs.

## Credentials and incident response

Earlier development archives were reported to include provider credentials,
a Telegram token and operator keys. Treat any affected copies as exposed
unless rotation is confirmed. Revoke affected API keys and tokens at their
issuers. Replace compromised signing keys through a coordinated operator-set
change; update trusted commitments and redeploy consumers as needed. Removing
a file or ignoring it in Git does not revoke a leaked credential.

Keep environment files, local quorum keys, wallet data and SQLite state
out of source control, support bundles, browser variables and build contexts.
Never send a private key to Explorer. The vector secrets are deliberately
public. The local Go signer is not constant-time. When using a Unix socket,
review the signing service separately. See [external signing](../oracle/typed-v2-runtime.md).

## Bind each application action to a feed

A multi-feed address identifies the verifier, not an asset. Pin the consumer address
and expected feed ID in the calling contract. Never derive both the requested ID
and the supplied certificate from the same untrusted request. BTC/USD and ETH/USD
share a schema. A valid price with the wrong ID must not authorize a payout.
The public slot and digest can identify which feed was used. Keep a separate
replay floor per feed when migrating; application claims need their own controls.

## Deployment review

- Restrict peer signing to the private network. Use TLS and an explicit
  browser origin. Trust forwarded client IPs only from controlled proxies.
- Preserve durable signing locks. Never restore stale voting state under a
  current key or allow two independent processes to sign with it.
- Pin the network descriptor, feed, schema, operator set, aggregation and
  time policy. The SDK preview and an HTTP 200 are not proof of quorum.
- Source manifests bind bytes, not source truth. Numeric manifests describe
  contributing sources but do not prove individual observations. Drand BLS
  verification is operator-side. A signed verified flag is not a BLS proof.
- Review Aztec 6 compiler diagnostics about Brillig constraints before a
  release. Local E2E skips proving by default; use \`VDI_PROVE=1\` for local proof checks. Successful simulation,
  compilation and local transactions do not replace proof testing.

See the [wire specification](../spec/attestation-v2.md) for normative
checks and [test coverage](testing.md) for the current test boundaries.
`)]},{section:`Network`,pages:[Z(`network/operators`,`Operators and sets`,`operators`,`# Operators and operator sets

A network is more than a list of HTTP addresses. An operator's URL tells you where to ask for data. Its public key tells the verifier whose signature to check.

## Identities and positions

A trusted operator set defines an ID, ordered public keys, threshold and allowed signature suites. The consumer pins a commitment to the expected set. A certificate refers to positions in the key list sorted by operator ID. The first position is zero, even if the first operator ID is one.

Changing a host URL does not itself change the signing key. Replacing a key changes the trusted configuration. Check the [registry commitment](../QUORUM.md) and coordinate a new consumer deployment before switching applications.

## Who proposes?

For each feed and slot the network chooses one proposer deterministically. Other members validate the proposal against local observations. The proposer collects signatures and publishes the certificate. A node can participate without serving the completed result.

Having three reachable nodes is necessary but not sufficient: the elected proposer must be available and enough members must agree. There is no automatic replacement proposer within that slot.

## What independence means

Five local processes help test message flow. They do not protect against loss of the host, shared credentials or common upstream outages. Evaluate who controls the keys, provider accounts, machines and backups. See [trust assumptions](trust.md) and [monitoring](monitoring.md).
`),X(`protocol/quorum`,`Operator quorum`,`docs/QUORUM.md`,`# Operator quorum and replay protection

The local profile uses three distinct signatures from five ordered keys.
Operator IDs identify processes. Certificate indices are zero-based positions
in the set ordered by ascending operator ID, not the IDs themselves.

## One feed, one round

1. [Runtime.Leader](../oracle/internal/typedfeeds/runtime.go) takes the last
   eight bytes of the feed ID as a big-endian integer. The proposer position
   is the round plus that offset modulo the number of operators.
2. The proposer obtains a typed observation and requests signatures over one
   header. Peers authenticate the proposer and validate the proposal against
   their own observations and feed policy.
3. Durable signing state prevents a second conflicting vote. The proposer
   persists a certificate after reaching threshold. Other operators may
   return 404 for that round even when they signed it.
4. [Explorer](../oracle/cmd/backend/README.md) polls the set. The consumer
   separately checks trusted membership, signatures and commitments and
   advances only the selected feed’s cursor, and only for a strictly newer round. Anyone can
   reuse the same signed header while current and fresh. Reading a round
   again does not authorize an operator to sign a different header.

There is no automatic replacement proposer within a round. A missed slot
does not authorize a second leader. [View changes](leader-failover-v1.md)
are a design proposal; storage primitives alone do not enable failover.

## Check a local registry

\`\`\`bash
(cd oracle && go run ./cmd/vdi-commitment ../quorum/operator_set.json)
\`\`\`

Use the set ID, commitment and ordered keys from trusted configuration.
Use the [SDK](../client/aztec-sdk/README.md) to assemble the constructor arguments. Never run two signers
with the same key and independent databases. Preserve signing locks during
upgrades; do not reset a volume to clear a signing error.
`),Z(`network/monitoring`,`Monitoring and troubleshooting`,`monitoring`,`# Monitoring and troubleshooting

Start with the failing layer. A working website does not imply a fresh feed, and a fresh feed does not imply a successful Aztec transaction.

## Check a local deployment

\`\`\`bash
curl -fsS http://127.0.0.1:18081/ready
curl -fsS http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v2/overview
curl -fsS http://127.0.0.1:8080/api/v2/operators
curl -fsS http://127.0.0.1:8080/api/v2/attestations/BTC/USD/latest
\`\`\`

## Interpret the result

| Symptom | First check | Next action |
| --- | --- | --- |
| Explorer shows demo data | Is overview returning JSON? | Check backend, proxy and browser origin |
| A single operator returns 404 | Is it the proposer for that slot? | Compare Explorer and the other operators |
| Repeated missing slots | Proposer connectivity, provider quotas, clocks | Inspect node logs and source counts |
| HTTP 409 | Conflicting verified certificates | Stop using the feed and preserve evidence |
| Unknown feed or unexpected decoder | Compare the exact feed name with the SDK and deployed registry revision | Check [registry changes](registry.md); a listing in Explorer is not sufficient |
| SDK reports a mismatch | Descriptor bytes, set, schema, scale and raw CBOR | Compare trusted records, not just display JSON |
| Simulation passes but submission fails | Block time and accepted cursor | Check the receipt and fetch a current round |
| Contract cannot be found | Aztec network, address and generated ABI | Confirm deployment and rebuild bindings |

## What to alert on

Track consecutive missed slots per feed, the age of the latest observation, time remaining for inclusion, reachable operators and certificate verification errors. Compare gaps to the configured slot duration, not the browser refresh rate. Alert on a verified conflict immediately. Keep provider tokens and signing keys out of diagnostic reports.

See [API examples](../../website/frontend/API_INTEGRATION.md) and [recovery guidance](persistence.md).
`)]},{section:`API reference`,pages:[X(`api/reference`,`Operator API`,`docs/api/v2.md`,"# VDI Oracle V2 HTTP API\n\nRead-only consumer API served by each operator's `vdi-node`. The response is transport data: clients must validate the 217-byte V2 header, commitments, certificate and operator signatures against their pinned network/feed/schema/operator-set policy. Never trust `signers` or `threshold` metadata without checking signatures.\n\nBase URL is the operator's configured `-listen` address. Routes are versioned under `/v2`. JSON is UTF-8. Canonical binary artifacts are base64 encoded in JSON responses unless stated otherwise. Feed IDs may contain `/`; keep the slash path form (for example `BTC/USD`).\n\nThe machine-readable route list is in [OpenAPI](../../spec/openapi-v2.yaml). For dashboard routes see [Explorer HTTP examples](../../website/frontend/API_INTEGRATION.md).\n\n## Routes\n\n| Method | Route | Description |\n|---|---|---|\n| GET | `/v2/status` | Protocol/operator metadata, round slot, proposer map, feed count and server time |\n| GET | `/healthz` | Liveness (same status body) |\n| GET | `/ready` | Readiness including configuration and durable SQLite availability; 503 when not ready |\n| GET | `/v2/feeds` | Sorted enabled registry definitions |\n| GET | `/v2/feeds/{feed_id}` | Feed registry definition |\n| GET | `/v2/attestations/{feed_id}/latest` | Full latest V2 certificate and artifacts |\n| GET | `/v2/attestations/{feed_id}/{round_id}` | Full certificate for a round |\n| GET | `/v2/operator-set` | Network ID, operator-set ID, threshold, suites, stable operator IDs and public keys |\n\nOperator-to-operator signing/coordination is a separate `/v2/typed/sign` POST endpoint and should remain on a private network. Do not expose it directly to public consumers.\n\n## Certificate response\n\nThe persisted certificate response contains `feed_id`, `round`, `issued_at`, `valid_until`, decoded `value`, and base64 `schema_cbor`, `value_cbor`, `manifest_cbor`, `header`, and `certificate`, plus informational `signers` and `source_verified` fields. `certificate` contains the quorum signatures over the same V2 header digest. Header fields include FeedID, SchemaHash, ValueHash, SourceCommitment, NetworkID, operator set, timestamps, round, source count, and aggregation ID.\n\n## Fetch a certificate\n\nFor the local Compose stack, port 18081 is node1. The proposer rotates;\na single operator may not have the requested certificate. Explorer on\nport 8080 aggregates history across the set.\n\n```bash\ncurl -fsS http://127.0.0.1:18081/ready\ncurl -fsS http://127.0.0.1:18081/v2/feeds/BTC/USD\ncurl -fsS http://127.0.0.1:18081/v2/operator-set\ncurl -fsS http://127.0.0.1:8080/api/v2/attestations/BTC/USD/latest\n```\n\nUse the embedded schema and manifest bytes. The operator does not serve\nseparate content-addressed schema or manifest routes. Explorer uses\n`schemaCbor`, `valueCbor` and `manifestCbor`. Keep original bytes; do not\nhash re-serialized display JSON. Interpret timestamps and round IDs from\nthe header as unsigned 64-bit integers.\n\n## Errors and freshness\n\nHandle plain-text operator errors as well as JSON responses. A malformed\nround can return 400, an unknown feed or missing local round 404, and\nunavailable persistence 503. A successful latest lookup is not a guarantee\nof freshness. Check the exclusive expiry and observation age before use.\nA healthy process can lack a certificate for a particular feed.\n\n### Round coverage\n\nExplorer overview returns `tickSeconds`, `currentRound`, `nextRoundAt` (UTC),\n`currentRoundCount` and `missingFeeds`. Counts are for this slot, not a count\nof unexpired certificates from earlier slots. A verified conflict quarantines\nthe feed for this operator set: latest and round reads return HTTP 409, and\nrecent lists omit that feed. Evidence remains in SQLite after history pruning.\nThe Explorer attestation view includes `observedAt` from the signed header.\n"),X(`api/http`,`Explorer HTTP examples`,`website/frontend/API_INTEGRATION.md`,`# Explorer HTTP examples

Use the Explorer origin for the dashboard, not a single operator. All routes below are GET unless noted. [Operator API](../../docs/api/v2.md) responses have a different envelope.

| Path | Use |
| --- | --- |
| \`/health\` | Backend liveness, not feed availability |
| \`/api/v2/overview?refresh=1\` | Request a poll; omit the query for the current snapshot |
| \`/api/v2/operators\`, \`/api/v2/operators/op-1\` | Operator telemetry |
| \`/api/v2/operator-set\` | Inspect public configuration, not a trust anchor |
| \`/api/v2/feeds\`, \`/api/v2/feeds/BTC/USD\` | List definitions or inspect one |
| \`/api/v2/attestations?limit=10\` | Recent history across feeds |
| \`/api/v2/attestations/BTC/USD/latest\` | Latest indexed certificate; replace latest with a decimal round for history |
| \`POST /api/feed-proposals\` | [Submit a proposal](../../docs/feed-proposals.md), outside consensus |

## Browser example

Run in the console on the Explorer origin. This displays telemetry, not an authenticated trade signal.

\`\`\`js
async function latest(feed) {
  const path = feed.split('/').map(encodeURIComponent).join('/');
  const res = await fetch('/api/v2/attestations/' + path + '/latest', {
    signal: AbortSignal.timeout(8000),
  });
  if (!res.ok) throw Error('Explorer HTTP ' + res.status);
  const a = await res.json();
  if (a.feedId !== feed || !a.certificate) throw Error('Unexpected response');
  return a;
}
const a = await latest('BTC/USD');
console.table({ feed: a.feedId, round: a.roundId, observed: a.observedAt,
  expires: a.validUntil, digest: a.digest });
\`\`\`

Explorer display timestamps are ISO strings. The signed header uses Unix seconds. For application logic, pass the original object to the [SDK](../../client/aztec-sdk/README.md) and use bigint fields from its decoded header. JSON numbers can lose precision.

## Handle failures

- **400:** check the round syntax and path. **404:** distinguish a missing API route from a feed with no indexed round by querying overview and the registry.
- **409:** a verified conflict quarantined the feed. Stop consumption and investigate with operators; do not bypass quarantine with a cached copy.
- **Timeout or 5xx:** back off and retry with a limit. Keep unavailable values distinct from zero. Never use fixtures in a transaction.
- **200 but stale:** inspect observation age and expiry. Check [network coverage](../../docs/api/v2.md) and wait for a new round.
`),X(`api/explorer`,`Explorer backend`,`oracle/cmd/backend/README.md`,`# Explorer backend

The [backend](main.go) polls the public operator APIs, verifies V2
certificates against the configured set, and stores history in SQLite.
It is not a signer. Do not give it operator private keys.

## Run locally

The [local stack](../../../README.md#run-a-local-quorum) serves Explorer on
port 8080 and uses container hostnames for operator URLs. To run the Go
backend outside Docker instead, use a public registry with host-reachable
URLs. The host normally cannot resolve the Docker names node1 to node5. From the repository root:

\`\`\`bash
cd oracle
go run ./cmd/backend -operator-set "$VDI_OPERATOR_SET_FILE" \\
  -v2-network-descriptor "$VDI_V2_NETWORK_DESCRIPTOR" \\
  -listen 127.0.0.1:8090 -db explorer.db
\`\`\`

Set both variables in your shell first. Use the same descriptor bytes as
the operators. The default poll period is 10 seconds, request timeout
2 seconds and retention 30 days. Set \`-static\` to a built frontend directory
to serve it alongside the API. Set \`-cors-origin\` to the intended origin.
Enable \`-trust-proxy\` only behind a proxy that controls forwarded headers.

## Verify operation

- \`GET /health\` checks the backend. \`GET /api/v2/overview?refresh=1\`
  requests an updated snapshot.
- \`/api/v2/operators\`, \`/api/v2/operator-set\` and \`/api/v2/feeds\` expose
  measured operators, public configuration and feed definitions.
- \`GET /api/v2/attestations?limit=10\` lists recent results. Append
  \`/BTC/USD/latest\` or \`/BTC/USD/{round}\` to the attestations path instead
  of using the query to retrieve one certificate.
- [Feed proposals](../../../docs/feed-proposals.md) are separate writes.
  Telegram notifications are optional and are not part of consensus.

Explorer attestation responses use camelCase fields; the [operator API](../../../docs/api/v2.md)
uses snake_case. The SDK accepts both. The Explorer operator-set response retains snake_case fields such as \`network_id\` and \`public_key_x\`. Check expiry independently of
historical verification. From the Go module run \`go test ./internal/explorer\`.
`)]},{section:`Operations`,pages:[Z(`ops/registry`,`Updating the feed registry`,`registry`,`# Updating the feed registry

Explorer, the SDK and the contract answer different questions. Explorer lists what operators publish. The SDK lists what its build understands. The deployed contract accepts only the feed policies compiled into its code. A new Explorer listing cannot update a deployed contract.

## Which feeds are compiled in?

| Profile | Feed IDs | Result |
| --- | --- | --- |
| Crypto prices | ADA/USD, AVAX/USD, AZTEC/USD, BNB/USD, BTC/USD, DOGE/USD, DOT/USD, ETH/USD, LINK/USD, SOL/USD, XRP/USD, ZEC/USD | Unsigned mantissa, scale 8 |
| FX prices | AUD/USD, CAD/USD, CHF/USD, CNY/USD, EUR/USD, GBP/USD, JPY/USD, NZD/USD | USD per unit of the base currency, scale 8 |
| Market sessions | LSE/MARKET_STATUS, NASDAQ/MARKET_STATUS, NYSE/MARKET_STATUS | Session enum |
| Beacons | DRAND/MAINNET, DRAND/QUICKNET | Beacon round and 32 randomness bytes |

There are 25 IDs and four decoder kinds. Crypto and FX share the numeric decoder. Mainnet and Quicknet have different chain checks. See [schema formats](../../oracle/FEEDS.md).

## When do I need a new address?

| Change | Action |
| --- | --- |
| Read another registered feed | Call \`forFeed(policy, name)\` on the same deployment |
| Refresh a certificate or change the delivery URL | Fetch again; keep the trusted network and operator policy |
| Add a feed, change its scale, schema or aggregation ID | Regenerate both registries, rebuild and deploy the updated consumer |
| Introduce a new value format | Also update the Go encoder, generator, SDK and Noir decoders and tests |
| Change the trusted network, operator set, TTL or maximum observation age | Deploy a new instance with the new constructor parameters |

## Regenerate from the operator definitions

1. Update the [numeric feed definitions](../../oracle/feeds.yaml) or [typed registry](../../oracle/internal/typedfeeds/registry.go). Confirm units, quote direction and source policy.
2. From the repository root, run the commands below. The [generator](../../oracle/cmd/gen-consumer-feeds/main.go) uses local schema encoders. It does not download prices or require signing keys.
3. Review [feeds.nr](../../contracts/aztec/vdi_consumer/vdi_consumer_contract/src/feeds.nr) and [feeds.ts](../../client/aztec-sdk/src/feeds.ts) together. Confirm the IDs, schema hashes, decoder kinds, scales and aggregation IDs. Update feed-count assertions and the catalog above when adding or removing IDs.

\`\`\`bash
(cd oracle && go run ./cmd/gen-consumer-feeds && go test ./cmd/gen-consumer-feeds)
(cd client/aztec-sdk && npm ci && npm run typecheck && npm test && npm run build)
(cd contracts/aztec/vdi_consumer && aztec compile && aztec test)
aztec codegen contracts/aztec/vdi_consumer/target/vdi_consumer_contract-VdiConsumer.json -o contracts/aztec/vdi_consumer/target/bindings
\`\`\`

The consistency test fails if either generated file differs from the operator definitions. It does not check an already deployed address. Run [integration tests](../testing.md) against the intended operator configuration before switching clients.

## Move applications safely

Keep a release record containing the Aztec network, address, artifact revision, SDK revision, network descriptor, set ID, public keys, commitment and time bounds. Never include private signing keys. A new instance starts with empty cursors. If rollback across deployments matters, enforce a minimum accepted round for each feed in the application. Preserve claim records separately.

Registry slot numbers are internal and can change when the sorted list changes. Use the full feed ID when querying the contract, never the array index.
`),X(`ops/runtime`,`Run an operator`,`oracle/typed-v2-runtime.md`,`# Running V2 operators

Run commands from the repository root. Use the five-node stack for local
development or the single-node template for a host with an external signer.
Do not mix their signing modes or databases.

## Five local operators

Follow [first setup](../README.md#run-a-local-quorum) to create a test
registry and node environments. Keep these files together. If a registry
or key is missing from an existing deployment, recover it rather than
generating unrelated keys over the existing state.

\`\`\`bash
docker compose -f docker-compose.quorum.yml ps
docker compose -f docker-compose.quorum.yml logs --tail 100 node1 explorer
curl -fsS http://127.0.0.1:18081/v2/status
curl -fsS http://127.0.0.1:8080/api/v2/attestations/BTC/USD/latest
\`\`\`

| Service | Host endpoint | Purpose |
| --- | --- | --- |
| node1 to node5 | 127.0.0.1, ports 18081-18085 | Operator API, mapped to container port 8081 |
| explorer | 127.0.0.1:8080 | UI and verified history across proposers |

The [Compose file](../docker-compose.quorum.yml) sets a one-minute slot,
40-minute TTL, six-minute default signing age and eight-second peer timeout.
Feed-specific age and provider quotas are separate. Membership, exact
network descriptor bytes and feed definitions must agree on every node.
The test stack explicitly enables the non-constant-time reference signer.

Stop with \`docker compose -f docker-compose.quorum.yml down\`. Keep the
volumes: they contain voting history and quota state. Do not roll back
signing state under an active key.

## One operator with an external signer

Set these Compose variables before using the
[single-node template](../docker-compose.operator.yml):

| Variable | Value |
| --- | --- |
| VDI_OPERATOR_ID | Registered operator ID, 1-255 |
| VDI_OPERATOR_SET_FILE | Public registry with reachable peer URLs |
| VDI_OPERATOR_ENV_FILE | Operator-specific environment, including VDI_V2_NETWORK_DESCRIPTOR and provider credentials |
| VDI_SIGNER_DIRECTORY | Directory containing signer.sock, accessible to container UID 10001 |
| VDI_FEEDS_FILE / VDI_OPERATOR_PORT | Optional overrides; defaults are oracle/feeds.yaml and 8081 |

\`\`\`bash
docker compose -f docker-compose.operator.yml up -d --build
curl -fsS http://127.0.0.1:8081/ready
\`\`\`

Do not set VDI_OPERATOR_SK in external mode. The [socket bridge](internal/signer/socket.go)
posts a 32-byte big-endian digest to \`/v2/sign-digest\` as
\`application/octet-stream\`. Return HTTP 200 with exactly 64 raw bytes
(suite 0x01, s then e). The node verifies responses against the registered
key. Startup checks key possession; failure does not enable a fallback key.
Both peer authentication and attestation signing use this interface.

## Diagnose missing rounds

- Check \`/healthz\` for liveness and \`/ready\` for durable storage readiness.
- Check \`/v2/status\` for the [elected proposer](../docs/QUORUM.md). A
  different operator may have no local certificate for that round.
- Compare [source availability](PROVIDERS.md), clock, network descriptor,
  registry ordering and peer reachability. Never expose the signing route
  as a public client API. See [security](../docs/SECURITY.md).
`),X(`ops/proposals`,`Feed proposals`,`docs/feed-proposals.md`,`# Feed proposals

Explorer accepts requests for new feeds at \`POST /api/feed-proposals\`.
A proposal creates a review record, not a registry entry, source fetch or
operator vote. The [Go handler](../oracle/internal/explorer/proposals.go)
defines the validation rules. Send JSON with Content-Type application/json.

\`\`\`json
{
  "category": "real_world_data",
  "requested_data": "Daily rainfall in Almaty",
  "description": "Total rainfall in millimetres for each UTC day.",
  "use_case": "Compare seasonal observations",
  "suggested_type": "decimal",
  "unit": "mm"
}
\`\`\`

Required fields are category, requested_data (120 characters), description
(3,000) and use_case (2,000). Choose crypto_digital_assets,
traditional_financial_markets, randomness_entropy or real_world_data.
These are review categories, not the runtime feed types.

Optional fields: suggested_sources (up to 20 strings, 1,500 characters
combined), desired_update_interval (40), unit (80), contact (160),
project_url (HTTP or HTTPS, 500) and suggested_type (decimal, bool, enum,
string, bytes or other). Omit the honeypot field. Unknown keys are rejected.

Success returns 201 with id, status and created_at. Expect 400 for invalid
input, 409 for a duplicate, 415 for incorrect content type and 429 for
rate limits. Respect Retry-After when present. The database is authoritative;
notification failures do not undo a save. Set VDI_TELEGRAM_BOT_TOKEN and
VDI_TELEGRAM_CHAT_ID only on the backend for notifications.

Test with \`(cd oracle && go test ./internal/explorer)\` rather than submitting
dummy proposals to a live service. For accepted requests see
[adding a feed](../oracle/FEEDS.md).
`),X(`ops/testing`,`Tests and local E2E`,`docs/testing.md`,`# Testing VDI

Run from the repository root. Install only the tools needed for the layer
you are changing. [CI](../.github/workflows/ci.yml) runs Go build/vet/race,
SDK type checking and tests, and standalone Noir verifier tests.

| Component | Toolchain | Command |
| --- | --- | --- |
| Go services | Go 1.27.5, CGO and a C compiler for race tests | \`(cd oracle && go build ./... && go vet ./... && go test -race ./...)\` |
| SDK | Node >=24.15, npm | \`(cd client/aztec-sdk && npm ci && npm run typecheck && npm test && npm run build)\` |
| Explorer UI and docs | Node ≥24.15, npm, Firefox | \`(cd website/frontend && npm ci && npm test && npm run build && node e2e/docs.mjs)\` |
| Verifier | Nargo 1.0.0 | \`(cd contracts/aztec/vdi_verifier && nargo test)\` |
| Consumer | Aztec 6.2.0 | \`(cd contracts/aztec/vdi_consumer && aztec compile && aztec test)\` |
| Cross-check | Go and both Noir toolchains | \`bash scripts/test-v2-crosscheck.sh\` |

The cross-check runs two Go packages and both Noir suites; run the SDK tests
separately. The [shared vectors](../spec/v2-vectors.json) are the reference
for wire bytes. The SDK checks commitments and transport, not Schnorr
verification.

## Multi-feed regression tests

From the consumer workspace run \`aztec test\` (the Aztec test environment is required).
Signed local fixtures exercise BTC/USD round 42 and ETH/USD round 41 on the same
address. A separate negative test requests ETH with a valid BTC certificate.
The fixtures use public test keys and intentionally broad test timestamps, not a deployment policy.
Run \`(cd oracle && go test ./cmd/gen-consumer-feeds)\` to check the generated
Noir and SDK registries against the operator schemas.

## Local end-to-end test

Use the [local five-operator setup](../oracle/typed-v2-runtime.md) with its
existing public registry in \`quorum/operator_set.json\`. Wait for certificates
to reach Explorer. The runner uses the existing Docker services on loopback
(18081-18085 and 8080); it does not generate keys, restart operators or clear
their databases. Requirements: Linux, Go, Node >=24.15, npm, Firefox, curl,
setsid and the Aztec 6.2.0 CLI installed via aztec-up. Leave ports 14173,
18090, 8880 and 8545 free.

\`\`\`bash
npm ci --prefix client/aztec-sdk
npm ci --prefix website/frontend
./scripts/test-e2e.sh
\`\`\`

The [runner](../scripts/test-e2e.sh) builds the SDK and UI, runs their tests,
opens the production frontend against the live Explorer in [headless
Firefox](../website/frontend/e2e/explorer.mjs), compiles VdiConsumer and starts
a fresh local Aztec network. It stops only its own network on exit.

The [chain test](../client/aztec-sdk/tests/e2e/live.mjs) checks all five feed
registries and compares Explorer's latest attestation per enabled feed with
the same round on the operators. The elected leader may be the only node
serving the full certificate. The test derives the set commitment from the
local registry, not the HTTP response. It deploys one contract for all profiles, checks independent cursors and same-schema substitution,
checks private results against SDK previews, submits local transactions and
checks the stored round. Two accounts submit the same certificate for each
profile. The BTC/USD test also repeats the first account's transaction and
checks that an older certificate fails. Modified values and signatures must
fail before any state change.
The local network uses test accounts. Wallet proving is off by default.
Set \`VDI_PROVE=1\` to generate ClientIVC proofs and check each transaction
with BBCircuitVerifier before submission. The local node alone is not proof
of verification. No external chain or production wallet is used.
For Altare on port 8080 run \`VDI_ALTARE=1 VDI_PROVE=1 bash scripts/test-e2e.sh\`
after two consecutive BTC/USD rounds. Override \`VDI_ALTARE_DIR\` only with a
trusted local directory containing the pinned registry and network descriptor.

For Go and Noir unit tests independent of live providers, run
\`bash scripts/test-v2-crosscheck.sh\`.

### Historical single-feed verification record (2026-12-31, Aztec 6.2.0)

Altare round 1998580: SDK cross-checked 25 feeds. The proving run generated
and independently verified 13 ClientIVC proofs before local submission.
BTC/USD, DRAND/MAINNET, DRAND/QUICKNET and LSE/MARKET_STATUS passed private
decoding, public cursor and reuse checks. The BTC rollback and modified
value/signature cases were rejected. This does not establish public testnet
acceptance. A clean build still produced 24 Brillig diagnostics across four
distinct aztec-nr locations (storage, get_contract_instance, nullifier utils
and private_context). Successful proof checks do not resolve those diagnostics.

### Capsule-only VDI 0.3.0

The live suite requires an Aztec local network on port 18090. Set
\`VDI_EXPLORER_API\` to override the default http://127.0.0.1:8080/api.
\`VDI_FIRST_ROUND=1\` skips the historical BTC lookup only when the previous
round does not exist. The default suite checks direct reads and reuse.
\`VDI_PAIR_ONLY=1\` focuses on simulating each feed and submitting the
two-capsule dApp call instead of submitting individual reads. Use
\`VDI_PROVE=1\` for independent ClientIVC verification. Start with a fresh
local L1: a previously accelerated clock can make valid certificates expire.
`)]}],a2=(e=``)=>e.charAt(0).toUpperCase()+e.slice(1),$=(e,t)=>({node:n,...r})=>g.jsx(e,{className:t,...r}),o2=Q.flatMap(e=>e.pages),s2={h2:$(`h2`,`font-sora phi-text-h2 font-bold pt-[1rem]`),h3:$(`h3`,`font-sora phi-text-lead font-bold`),p:$(`p`,`phi-text-body text-[#F4F0E9]/70`),ul:$(`ul`,`list-disc pl-[1.618rem] space-y-[0.382rem] text-[#F4F0E9]/70`),ol:$(`ol`,`list-decimal pl-[1.618rem] space-y-[0.382rem] text-[#F4F0E9]/70`),a:$(`a`,`text-[#D6A66A] underline`),code:$(`code`,`font-mono text-[#D6A66A]`),pre:({children:e})=>{let t=e.props.className?.replace(/^language-/,``)||`text`;return g.jsx(_,{title:`Example`,language:t,code:String(e.props.children).replace(/\n$/,``)})},table:({node:e,...t})=>g.jsx(`div`,{className:`overflow-x-auto rounded-lg border border-white/10`,children:g.jsx(`table`,{className:`w-full phi-text-sm border-collapse`,...t})}),th:$(`th`,`border-b border-white/10 py-[0.618rem] px-[0.786rem] text-left text-[#F4F0E9]/50`),td:$(`td`,`border-b border-white/5 py-[0.618rem] px-[0.786rem] text-[#F4F0E9]/75`)};function c2({initialSlug:t=`introduction/overview`}){let n=Q.some(e=>e.pages.some(e=>e.slug===t))?t:`introduction/overview`;h.useEffect(()=>{window.scrollTo(0,0)},[n]);let[r,s]=h.useState(``),[c,l]=h.useState(()=>Q.reduce((e,t)=>({...e,[t.section]:t.pages.some(e=>e.slug===n)}),{})),u=h.useMemo(()=>{for(let e of Q){let t=e.pages.find(e=>e.slug===n);if(t)return{...t,section:e.section}}return{...Q[0].pages[0],section:Q[0].section}},[n]),d=o2.findIndex(e=>e.slug===n),f=o2[d-1],p=o2[d+1],_=h.useMemo(()=>{let e=r.trim().toLowerCase();return e?Q.map(t=>({...t,pages:t.pages.filter(n=>`${n.title} ${t.section} ${n.content_markdown||``}`.toLowerCase().includes(e))})).filter(e=>e.pages.length>0):Q},[r]),v=e=>l(t=>({...t,[e]:!t[e]}));return g.jsxs(`div`,{className:`grid grid-cols-1 phi-docs-grid`,children:[g.jsxs(`aside`,{className:`space-y-[1rem] mb-[1.618rem] lg:mb-0 lg:sticky lg:top-24 lg:self-start lg:max-h-[calc(100vh-7rem)] lg:overflow-y-auto`,children:[g.jsxs(`div`,{className:`relative`,children:[g.jsx(i,{className:`w-3.5 h-3.5 text-[#F4F0E9]/40 absolute left-[0.786rem] top-1/2 -translate-y-1/2`}),g.jsx(`input`,{type:`text`,value:r,onChange:e=>s(e.target.value),"aria-label":`Search documentation`,placeholder:`Search documentation…`,className:`w-full rounded-md border border-white/10 bg-[#292929]/60 pl-[2.1rem] pr-[0.786rem] py-[0.382rem] phi-text-sm text-[#F4F0E9] placeholder:text-[#F4F0E9]/35 focus:outline-none focus:border-[#D6A66A]/60`})]}),!_.length&&g.jsx(`p`,{role:`status`,children:`No matching guides. Try “BTC/USD” or “quorum”.`}),g.jsx(`div`,{className:`space-y-[0.382rem]`,children:_.map(t=>g.jsxs(`div`,{className:`space-y-[0.236rem]`,children:[g.jsxs(`button`,{type:`button`,"aria-expanded":!!(r.trim()||c[t.section]),onClick:()=>v(t.section),className:`w-full flex items-center justify-between px-[0.618rem] py-[0.382rem] phi-text-micro uppercase tracking-wider font-semibold text-[#F4F0E9]/55 hover:text-[#F4F0E9]`,children:[g.jsx(`span`,{className:`phi-text-body`,children:t.section}),c[t.section]?g.jsx(m,{className:`w-3.5 h-3.5`}):g.jsx(e,{className:`w-3.5 h-3.5`})]}),(r.trim()||c[t.section])&&g.jsx(`div`,{className:`space-y-[0.236rem] pl-[0.382rem]`,children:t.pages.map(e=>{let t=n===e.slug;return g.jsxs(`a`,{href:`#/docs/`+e.slug,"aria-current":t?`page`:void 0,className:`w-full flex items-center justify-between gap-[0.618rem] text-left px-[0.618rem] py-[0.382rem] rounded phi-text-sm transition-colors ${t?`bg-[#D6A66A]/15 text-[#D6A66A] font-medium`:`text-[#F4F0E9]/65 hover:text-[#F4F0E9] hover:bg-white/5`}`,children:[g.jsx(`span`,{className:`truncate phi-text-sm`,children:e.title}),g.jsx(`span`,{className:`w-1.5 h-1.5 rounded-full shrink-0 ${a2(e.status)===`Implemented`?`bg-[#B7D7C0]`:a2(e.status)===`Experimental`?`bg-[#D6A66A]`:`bg-white/30`}`})]},e.slug)})})]},t.section))})]}),g.jsxs(`article`,{className:`space-y-[1.618rem] min-w-0`,children:[g.jsxs(`div`,{className:`border-b border-white/10 pb-[1.618rem] space-y-[0.618rem]`,children:[g.jsxs(`div`,{className:`phi-text-sm text-[#F4F0E9]/50 font-mono`,children:[u.section,` / `,u.title]}),g.jsxs(`div`,{className:`flex flex-wrap items-center justify-between gap-[1rem]`,children:[g.jsx(`h1`,{className:`font-sora phi-text-h2 font-bold text-[#F4F0E9]`,children:u.title}),g.jsx(o,{status:a2(u.status)})]})]}),u.slug===`introduction/overview`&&g.jsx(`img`,{src:`./images/Docs.jpeg`,alt:`VDI banner`,className:`w-full h-48 object-cover object-right rounded-xl`}),g.jsx(`div`,{className:`space-y-[1rem] [overflow-wrap:anywhere]`,children:g.jsx(sm,{remarkPlugins:[i2],components:{...s2,a:function({href:e=``,children:t}){if(/^(https?:|mailto:|#)/.test(e))return g.jsx(`a`,{className:`text-[#D6A66A] underline`,href:e,children:t});let n=new URL(e,`https://docs.local/`+u.path),r=n.pathname.slice(1),i=Q.find(e=>e.pages.some(e=>e.path===r));if(i){let e=i.pages.find(e=>e.path===r);return g.jsx(`a`,{className:`text-[#D6A66A] underline`,href:`#/docs/`+e.slug,children:t})}let o=r.endsWith(`/`)?`tree`:`blob`;return g.jsx(`a`,{className:`text-[#D6A66A] underline`,href:a+`/`+o+`/main/`+r+n.hash,target:`_blank`,rel:`noreferrer`,children:t})}},children:(u.content_markdown||``).replace(/^# .*\n+/,``)})}),g.jsxs(`nav`,{"aria-label":`Related documentation`,className:`flex justify-between gap-4 border-t border-white/10 pt-5 text-[#D6A66A]`,children:[f&&g.jsxs(`a`,{href:`#/docs/`+f.slug,children:[`← `,f.title]}),p&&g.jsxs(`a`,{className:`ml-auto text-right`,href:`#/docs/`+p.slug,children:[p.title,` →`]})]})]})]})}export{c2 as DocsPage};